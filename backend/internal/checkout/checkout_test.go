package checkout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/analytics"
	"marketplace/internal/auth"
	"marketplace/internal/catalog"
	"marketplace/internal/platform/db"
	"marketplace/internal/platform/testdb"
)

// Offer 1 (Witcher, €9.00) has 3 keys, offer 2 (Elden, €30.00) has 1 and offer 3
// (Witcher, €5.00) isn't active. Keys are added by newShop, encrypted.
const fixtureSQL = `
TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers;
TRUNCATE analytics.product_sales;
TRUNCATE commerce.keys, commerce.payments, commerce.order_items, commerce.orders;
TRUNCATE identity.sessions, identity.users;
INSERT INTO catalog.sellers (id, name, rating, sales_count, joined_at) VALUES (1, 'A', 4.5, 10, now()), (2, 'B', 4, 10, now());
INSERT INTO catalog.products (id, slug, title, platform, region, type, cover_url) VALUES
	(1, 'witcher', 'Witcher', 'steam', 'global', 'game', '/c/1'), (2, 'elden', 'Elden', 'xbox', 'eu', 'game', '/c/2');
INSERT INTO catalog.offers (id, product_id, seller_id, price_cents, is_active) VALUES
	(1, 1, 1, 900, true), (2, 2, 1, 3000, true), (3, 1, 2, 500, false);
INSERT INTO analytics.product_sales VALUES (1, 100);`

const testSecret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" // 32 zero bytes

// shop is the API with a clock that a test can move.
type shop struct {
	t   *testing.T
	tx  pgx.Tx
	mux *http.ServeMux
	now time.Time
}

func newShop(t *testing.T) *shop {
	t.Helper()
	tx := testdb.Begin(t)
	s := &shop{t: t, tx: tx, mux: http.NewServeMux(), now: time.Now()}
	s.exec(fixtureSQL)
	keyCipher, err := NewKeyCipher(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	for i, offerID := range []int64{1, 1, 1, 2} {
		s.exec(`INSERT INTO commerce.keys (offer_id, code_encrypted) VALUES ($1, $2)`,
			offerID, keyCipher.Encrypt(fmt.Sprintf("DEMO-%d", i+1)))
	}

	service := Service{DB: tx, Catalog: catalog.Reader{DB: tx}, Sales: analytics.Sales{DB: tx},
		Provider: FakeProvider{}, Cipher: keyCipher, Now: func() time.Time { return s.now }}
	s.mux.Handle("POST /api/auth/register", auth.RegisterHandler(tx))
	s.mux.Handle("POST /api/checkout", auth.Require(tx, service.CheckoutHandler))
	s.mux.Handle("GET /api/payments/{id}", auth.Require(tx, service.PaymentHandler))
	s.mux.Handle("POST /api/payments/fake/{id}/confirm", auth.Require(tx, service.ConfirmFakeHandler))
	s.mux.Handle("GET /api/orders", auth.Require(tx, service.OrdersHandler))
	s.mux.Handle("GET /api/orders/{id}", auth.Require(tx, service.OrderHandler))
	return s
}

func (s *shop) exec(sql string, args ...any) {
	s.t.Helper()
	if _, err := s.tx.Exec(context.Background(), sql, args...); err != nil {
		s.t.Fatal(err)
	}
}

// count runs a query that returns one number.
func (s *shop) count(sql string) int {
	s.t.Helper()
	var n int
	if err := s.tx.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		s.t.Fatal(err)
	}
	return n
}

// wantKeys checks how many keys are available, reserved and sold.
func (s *shop) wantKeys(available, reserved, sold int) {
	s.t.Helper()
	got := [3]int{}
	for i, status := range []string{"available", "reserved", "sold"} {
		got[i] = s.count(`SELECT count(*) FROM commerce.keys WHERE status = '` + status + `'`)
	}
	if want := [3]int{available, reserved, sold}; got != want {
		s.t.Errorf("available, reserved, sold = %v, want %v", got, want)
	}
}

// buyer is a signed-in user.
type buyer struct {
	*shop
	cookie *http.Cookie
}

func (s *shop) newBuyer(name string) buyer {
	s.t.Helper()
	b := buyer{shop: s}
	rec := b.do("POST", "/api/auth/register", `{"email": "`+name+`@example.com", "password": "correct horse"}`)
	b.cookie = rec.Result().Cookies()[0]
	return b
}

func (b buyer) do(method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if b.cookie != nil {
		r.AddCookie(b.cookie)
	}
	rec := httptest.NewRecorder()
	b.mux.ServeHTTP(rec, r)
	return rec
}

// call calls the API, checks the status and reads the answer as a T.
func call[T any](b buyer, status int, method, path, body string) T {
	b.t.Helper()
	rec := b.do(method, path, body)
	if rec.Code != status {
		b.t.Fatalf("%s %s %s: got %d %s, want %d", method, path, body, rec.Code, rec.Body, status)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		b.t.Fatal(err)
	}
	return v
}

func (b buyer) checkout(items string) Placed {
	b.t.Helper()
	return call[Placed](b, 201, "POST", "/api/checkout", `{"items": [`+items+`]}`)
}

func (b buyer) confirm(status int, p Placed, outcome string) Order {
	b.t.Helper()
	path := fmt.Sprintf("/api/payments/fake/%d/confirm", p.PaymentID)
	return call[Order](b, status, "POST", path, `{"outcome": "`+outcome+`"}`)
}

func (b buyer) payment(p Placed) Payment {
	b.t.Helper()
	return call[Payment](b, 200, "GET", fmt.Sprintf("/api/payments/%d", p.PaymentID), "")
}

const (
	twoWitchers = `{"offerId": 1, "qty": 2}`
	oneElden    = `{"offerId": 2, "qty": 1}`
)

func TestC1SignedOutIs401(t *testing.T) {
	visitor := buyer{shop: newShop(t)}
	for _, path := range []string{"POST /api/checkout", "GET /api/orders", "GET /api/orders/1",
		"GET /api/payments/1", "POST /api/payments/fake/1/confirm"} {
		method, url, _ := strings.Cut(path, " ")
		if rec := visitor.do(method, url, `{}`); rec.Code != 401 {
			t.Errorf("%s: got %d, want 401", path, rec.Code)
		}
	}
}

func TestC2PricesComeFromTheDatabase(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(`{"offerId": 1, "qty": 2, "price": 1, "priceCents": 1}, {"offerId": 2, "qty": 1, "unitPriceCents": 1}`)
	if placed.RedirectURL != fmt.Sprintf("/pay/%d", placed.PaymentID) {
		t.Errorf("redirect URL = %q", placed.RedirectURL)
	}
	p := ann.payment(placed)
	if p.AmountCents != 2*900+3000 || p.Status != "pending" || p.Currency != "EUR" {
		t.Errorf("payment = %+v", p)
	}
	if left := p.ReservedUntil.Sub(ann.now); left < 14*time.Minute || left > 15*time.Minute {
		t.Errorf("reserved for %v", left)
	}
	ann.wantKeys(1, 3, 0)
}

func TestC3UnavailableItemsOrderNothing(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	for _, tt := range []struct {
		items string
		want  []Problem
	}{
		{twoWitchers + `, {"offerId": 2, "qty": 2}`, []Problem{{2, "out_of_stock", 1}}},
		{`{"offerId": 1, "qty": 4}, {"offerId": 2, "qty": 3}`, []Problem{{1, "out_of_stock", 3}, {2, "out_of_stock", 1}}},
		{oneElden + `, {"offerId": 3, "qty": 1}, {"offerId": 99, "qty": 1}`, []Problem{{3, "unavailable", 0}, {99, "unavailable", 0}}},
	} {
		type answer struct {
			Error struct{ Code, Message string }
			Items []Problem
		}
		got := call[answer](ann, 409, "POST", "/api/checkout", `{"items": [`+tt.items+`]}`)
		if !slices.Equal(got.Items, tt.want) || got.Error.Code != "items_unavailable" || got.Error.Message == "" {
			t.Errorf("%s: got %+v, want %+v", tt.items, got, tt.want)
		}
	}
	if n := ann.count(`SELECT count(*) FROM commerce.orders`); n != 0 {
		t.Errorf("%d orders were created", n)
	}
	ann.wantKeys(4, 0, 0)
}

func TestCheckoutChecksInput(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	for _, body := range []string{
		``, `[]`, `{}`, `{"items": []}`,
		`{"items": [{"offerId": 1}]}`,
		`{"items": [{"offerId": 1, "qty": -1}]}`,
		`{"items": [{"offerId": 1, "qty": 11}]}`,
		`{"items": [{"offerId": 1, "qty": 1.5}]}`,
		`{"items": [{"offerId": 1, "qty": 1}, {"offerId": 1, "qty": 1}]}`,
		`{"items": [{"offerId": 1, "qty": 1}` + strings.Repeat(`, {"offerId": 2, "qty": 1}`, 20) + `]}`,
	} {
		if rec := ann.do("POST", "/api/checkout", body); rec.Code != 400 {
			t.Errorf("%s: got %d, want 400", body, rec.Code)
		}
	}
	placed := ann.checkout(oneElden)
	for _, body := range []string{``, `{}`, `{"outcome": "paid"}`} {
		if rec := ann.do("POST", fmt.Sprintf("/api/payments/fake/%d/confirm", placed.PaymentID), body); rec.Code != 400 {
			t.Errorf("confirm %s: got %d, want 400", body, rec.Code)
		}
	}
}

// C5, C6 and H8.
func TestPayingDeliversTheKeysOnce(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(twoWitchers + `, ` + oneElden)

	// Not paid yet, so there are no keys to see.
	orderPath := fmt.Sprintf("/api/orders/%d", ann.payment(placed).OrderID)
	if rec := ann.do("GET", orderPath, ""); rec.Code != 200 || strings.Contains(rec.Body.String(), "keys") {
		t.Errorf("unpaid order: %d %s", rec.Code, rec.Body)
	}

	first := ann.confirm(200, placed, "success")
	if first.Status != "paid" || len(first.Items) != 2 {
		t.Fatalf("order = %+v", first)
	}
	if !slices.Equal(first.Items[0].Keys, []string{"DEMO-1", "DEMO-2"}) || !slices.Equal(first.Items[1].Keys, []string{"DEMO-4"}) {
		t.Errorf("items = %+v", first.Items)
	}
	ann.wantKeys(1, 0, 3)

	// Again, and even with another outcome: nothing changes.
	for _, outcome := range []string{"success", "decline"} {
		again := ann.confirm(200, placed, outcome)
		if again.Status != "paid" || !slices.Equal(again.Items[0].Keys, first.Items[0].Keys) {
			t.Errorf("second time (%s): %+v", outcome, again)
		}
	}
	ann.wantKeys(1, 0, 3)
	if n := ann.count(`SELECT units_sold FROM analytics.product_sales WHERE product_id = 1`); n != 102 {
		t.Errorf("product 1: %d units sold, want 100 + 2", n)
	}
	if n := ann.count(`SELECT units_sold FROM analytics.product_sales WHERE product_id = 2`); n != 1 {
		t.Errorf("product 2: %d units sold, want 1", n) // it had no counter yet
	}
	if rec := ann.do("GET", "/api/orders", ""); strings.Contains(rec.Body.String(), "DEMO") {
		t.Errorf("the list of orders contains keys: %s", rec.Body)
	}
}

func TestC7DeclineFreesTheKeys(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(twoWitchers)
	if order := ann.confirm(200, placed, "decline"); order.Status != "failed" || order.Items[0].Keys != nil {
		t.Errorf("order = %+v", order)
	}
	ann.wantKeys(4, 0, 0)

	// A success afterwards can't turn it into a paid order.
	if order := ann.confirm(200, placed, "success"); order.Status != "failed" {
		t.Errorf("order = %+v", order)
	}
	ann.wantKeys(4, 0, 0)
	if n := ann.count(`SELECT units_sold FROM analytics.product_sales WHERE product_id = 1`); n != 100 {
		t.Errorf("%d units sold, want the 100 from before", n)
	}
}

func TestC8OrdersArePrivate(t *testing.T) {
	s := newShop(t)
	ann, bob := s.newBuyer("ann"), s.newBuyer("bob")
	first := ann.checkout(twoWitchers)
	s.now = s.now.Add(time.Minute)
	second := ann.checkout(oneElden)
	s.exec(`UPDATE commerce.orders SET status = status`) // rows move, so the order isn't just luck

	type list struct{ Items []Order }
	mine := call[list](ann, 200, "GET", "/api/orders", "").Items
	if len(mine) != 2 || mine[0].PaymentID != second.PaymentID || mine[1].PaymentID != first.PaymentID {
		t.Fatalf("Ann's orders, want the newest first: %+v", mine)
	}
	if mine[0].Items[0].Title != "Elden" || mine[1].Items[0].Title != "Witcher" || mine[1].Items[0].Quantity != 2 {
		t.Errorf("items are in the wrong order: %+v", mine)
	}
	if rec := bob.do("GET", "/api/orders", ""); rec.Body.String() != `{"items":[]}`+"\n" {
		t.Errorf("Bob's orders = %s", rec.Body)
	}

	orderPath, paymentPath := fmt.Sprintf("/api/orders/%d", mine[0].ID), fmt.Sprintf("/api/payments/%d", first.PaymentID)
	for _, request := range []string{"GET " + orderPath, "GET " + paymentPath,
		"POST " + fmt.Sprintf("/api/payments/fake/%d/confirm", first.PaymentID),
		"GET /api/orders/999999", "GET /api/orders/x", "GET /api/payments/999999"} {
		method, path, _ := strings.Cut(request, " ")
		if rec := bob.do(method, path, `{"outcome": "success"}`); rec.Code != 404 {
			t.Errorf("Bob: %s: got %d, want 404", request, rec.Code)
		}
	}
	if rec := ann.do("GET", orderPath, ""); rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Ann's own order: %d, Cache-Control %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	s.wantKeys(1, 3, 0) // Bob paid for nothing
}

func TestC9OrdersKeepTheirPrices(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(twoWitchers)
	ann.exec(`UPDATE catalog.offers SET price_cents = 9999; UPDATE catalog.products SET title = 'Renamed'`)
	order := ann.confirm(200, placed, "success")
	if order.TotalCents != 1800 || order.Items[0].UnitPriceCents != 900 || order.Items[0].Title != "Witcher" {
		t.Errorf("order = %+v", order)
	}
}

func TestC10LateReservationsAreFree(t *testing.T) {
	s := newShop(t)
	ann, bob := s.newBuyer("ann"), s.newBuyer("bob")
	late := ann.checkout(oneElden)

	s.now = s.now.Add(15*time.Minute - time.Second)
	if rec := bob.do("POST", "/api/checkout", `{"items": [`+oneElden+`]}`); rec.Code != 409 {
		t.Fatalf("one second too early: got %d, want 409", rec.Code)
	}
	s.now = s.now.Add(time.Second)
	if got := ann.payment(late).Status; got != "expired" {
		t.Errorf("status = %s, want expired", got)
	}
	bobs := bob.checkout(oneElden)

	for range 2 { // the second time too
		ann.confirm(409, late, "success")
	}
	if got := ann.payment(late).Status; got != "expired" {
		t.Errorf("status = %s, want expired", got)
	}
	if order := bob.confirm(200, bobs, "success"); !slices.Equal(order.Items[0].Keys, []string{"DEMO-4"}) {
		t.Errorf("Bob's order = %+v", order)
	}
	s.wantKeys(3, 0, 1)
}

// Also if nobody else wanted the keys, paying too late doesn't work.
func TestC10LatePaymentIsRefused(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(twoWitchers)
	ann.now = ann.now.Add(15 * time.Minute) // ann.now is the shop's clock
	ann.confirm(409, placed, "success")
	ann.wantKeys(4, 0, 0)
	if n := ann.count(`SELECT count(*) FROM commerce.payments WHERE status = 'declined'`); n != 1 {
		t.Error("the payment wasn't refused")
	}
}

// If someone takes a key right at the deadline, the order can't be paid half.
func TestMissingKeyExpiresTheOrder(t *testing.T) {
	ann := newShop(t).newBuyer("ann")
	placed := ann.checkout(twoWitchers)
	ann.exec(`UPDATE commerce.keys SET status = 'available', reserved_until = NULL, order_item_id = NULL
		WHERE id = (SELECT min(id) FROM commerce.keys WHERE status = 'reserved')`)
	ann.confirm(409, placed, "success")
	ann.wantKeys(4, 0, 0)
}

func TestC11KeysAreEncrypted(t *testing.T) {
	s := newShop(t)
	if n := s.count(`SELECT count(*) FROM commerce.keys WHERE position(convert_to('DEMO', 'UTF8') IN code_encrypted) > 0`); n != 0 {
		t.Errorf("%d keys are stored as they are", n)
	}

	c, err := NewKeyCipher(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	a, b := c.Encrypt("DEMO-1"), c.Encrypt("DEMO-1")
	if bytes.Equal(a, b) {
		t.Error("the same key gave the same result twice")
	}
	if code, err := c.Decrypt(a); code != "DEMO-1" || err != nil {
		t.Errorf("got %q, %v", code, err)
	}
	a[len(a)-1]++
	other, err := NewKeyCipher("//////////////////////////////////////////8=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Decrypt(a); err == nil {
		t.Error("changed data was accepted")
	}
	if _, err := other.Decrypt(b); err == nil {
		t.Error("another secret can read the key")
	}

	for _, secret := range []string{"", "my-secret-text", "AAAA", testSecret + "AAAA"} {
		if _, err := NewKeyCipher(secret); err == nil || (secret != "" && strings.Contains(err.Error(), secret)) {
			t.Errorf("secret %q: error %v", secret, err)
		}
	}
}

// fakeCatalog sells offer raceOffer. The race test saves its rows for real, and
// this way none of them are in the catalog, where other tests would see them.
type fakeCatalog struct{}

const raceOffer = 999_999_001

func (fakeCatalog) ProductsByOffer(context.Context, []int64) (map[int64]catalog.OfferedProduct, error) {
	product := catalog.Product{ID: 1, Title: "Race", Platform: "steam", Region: "global"}
	return map[int64]catalog.OfferedProduct{raceOffer: {Product: product, PriceCents: 100}}, nil
}

// noSales doesn't count anything.
type noSales struct{}

func (noSales) AddSold(context.Context, pgx.Tx, int64, int64) error { return nil }

// slowProvider keeps each checkout busy for a moment while it holds a key, so the
// buyers in the race really overlap.
type slowProvider struct{}

func (slowProvider) CreatePayment(context.Context, int64, int64, string) (string, error) {
	time.Sleep(200 * time.Millisecond)
	return "", nil
}

// raceShop uses real connections, because one transaction can't race with itself.
func raceShop(t *testing.T) Service {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Open(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	clean := func() {
		_, err := pool.Exec(ctx, `
			DELETE FROM commerce.keys WHERE offer_id = 999999001;
			DELETE FROM commerce.payments WHERE order_id IN (SELECT id FROM commerce.orders WHERE user_id < 0);
			DELETE FROM commerce.order_items WHERE offer_id = 999999001;
			DELETE FROM commerce.orders WHERE user_id < 0;`)
		if err != nil {
			t.Error(err)
		}
	}
	clean() // what a test that was stopped halfway left behind
	t.Cleanup(clean)
	if _, err := pool.Exec(ctx, `INSERT INTO commerce.keys (offer_id, code_encrypted) VALUES ($1, '')`, raceOffer); err != nil {
		t.Fatal(err)
	}
	return Service{DB: pool, Catalog: fakeCatalog{}, Sales: noSales{}, Provider: slowProvider{}, Now: time.Now}
}

func TestC4TenBuyersOneKey(t *testing.T) {
	service := raceShop(t)
	start := make(chan struct{})
	results := make(chan error, 10)
	for i := range 10 {
		go func() {
			<-start // all at once
			_, err := service.Checkout(context.Background(), int64(-1-i), []Item{{OfferID: raceOffer, Quantity: 1}})
			results <- err
		}()
	}
	close(start)

	won := 0
	for range 10 {
		err := <-results
		var problems ProblemsError
		switch {
		case err == nil:
			won++
		case !errors.As(err, &problems) || problems.Problems[0] != (Problem{raceOffer, "out_of_stock", 0}):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 {
		t.Errorf("%d buyers got the only key", won)
	}
	var orders, reserved int
	err := service.DB.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM commerce.orders WHERE user_id < 0),
		       (SELECT count(*) FROM commerce.keys WHERE offer_id = $1 AND status = 'reserved')`, raceOffer).Scan(&orders, &reserved)
	if err != nil {
		t.Fatal(err)
	}
	if orders != 1 || reserved != 1 {
		t.Errorf("%d orders and %d reserved keys, want 1 and 1", orders, reserved)
	}
}

// C6, but with all confirmations at the same moment: only one of them counts, and
// the others see what it did.
func TestC6ConfirmingAtTheSameMoment(t *testing.T) {
	service := raceShop(t)
	ctx := context.Background()
	placed, err := service.Checkout(ctx, -1, []Item{{OfferID: raceOffer, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 10 {
		outcome := OutcomeSuccess
		if i%2 == 0 {
			outcome = OutcomeDecline
		}
		wg.Go(func() {
			if _, err := service.Fulfil(ctx, placed.PaymentID, outcome); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	var states string
	err = service.DB.QueryRow(ctx, `
		SELECT concat_ws(' ', p.status, o.status, (SELECT status FROM commerce.keys WHERE offer_id = $1))
		FROM commerce.payments p JOIN commerce.orders o ON o.id = p.order_id
		WHERE p.id = $2`, raceOffer, placed.PaymentID).Scan(&states)
	if err != nil {
		t.Fatal(err)
	}
	if states != "succeeded paid sold" && states != "declined failed available" {
		t.Errorf("payment, order and key don't agree: %s", states)
	}
}
