// Command api runs the marketplace HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketplace/internal/analytics"
	"marketplace/internal/auth"
	"marketplace/internal/catalog"
	"marketplace/internal/checkout"
	"marketplace/internal/health"
	"marketplace/internal/homepage"
	"marketplace/internal/marketing"
	"marketplace/internal/platform/config"
	"marketplace/internal/platform/db"
	"marketplace/internal/platform/httpx"
	"marketplace/internal/promo"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	keyCipher, err := checkout.NewKeyCipher(cfg.KeySecret)
	if err != nil {
		return err
	}

	// Stop cleanly on Ctrl+C locally, or SIGTERM when Render shuts us down.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Don't refuse to start if the DB is down: /api/health reports it instead.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	if err := pool.Ping(pingCtx); err != nil {
		slog.Warn("database not reachable yet", "err", err)
	} else {
		slog.Info("database connected")
	}
	cancel()

	// The modules that need each other are connected here.
	sales := analytics.Sales{DB: pool}
	products := catalog.Reader{DB: pool}
	shop := checkout.Service{DB: pool, Catalog: products, Sales: sales,
		Provider: checkout.FakeProvider{}, Cipher: keyCipher, Now: time.Now}
	deals := promo.Deals{DB: pool, Catalog: products}
	blocks := map[string]homepage.BlockProvider{
		"hero_banner":  marketing.HeroBanner{DB: pool},
		"best_sellers": analytics.BestSellers{Sales: sales, Catalog: products},
		"deals":        deals,
	}

	mux := http.NewServeMux()
	mux.Handle("GET /api/health", health.Handler(db.NewReady(pool), 2*time.Second))
	mux.Handle("GET /api/homepage", homepage.Handler(pool, blocks))
	mux.Handle("GET /api/products", catalog.ListHandler(pool, sales))
	mux.Handle("GET /api/products/{slug}", catalog.ProductHandler(pool, shop, deals))
	mux.Handle("GET /api/offers", catalog.OffersHandler(pool, shop))
	mux.Handle("GET /api/search/suggest", catalog.SuggestHandler(pool))
	mux.Handle("GET /api/covers/{file}", catalog.CoverHandler(pool))
	mux.Handle("POST /api/auth/register", auth.RegisterHandler(pool))
	mux.Handle("POST /api/auth/login", auth.LoginHandler(pool))
	mux.Handle("POST /api/auth/logout", auth.LogoutHandler(pool))
	mux.Handle("GET /api/auth/me", auth.Require(pool, auth.MeHandler))
	mux.Handle("POST /api/checkout", auth.Require(pool, shop.CheckoutHandler))
	mux.Handle("GET /api/payments/{id}", auth.Require(pool, shop.PaymentHandler))
	mux.Handle("POST /api/payments/fake/{id}/confirm", auth.Require(pool, shop.ConfirmFakeHandler))
	mux.Handle("GET /api/orders", auth.Require(pool, shop.OrdersHandler))
	mux.Handle("GET /api/orders/{id}", auth.Require(pool, shop.OrderHandler))
	mux.HandleFunc("/api/", httpx.NotFound)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.Chain(mux, httpx.RequestID, httpx.Logger, httpx.Recover),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	return srv.Shutdown(shutdownCtx)
}
