-- Extensions the app relies on. All three are "trusted" extensions,
-- so the database owner can create them without superuser rights (Neon too).
CREATE EXTENSION IF NOT EXISTS pg_trgm;   -- trigram similarity for typo-tolerant search
CREATE EXTENSION IF NOT EXISTS unaccent;  -- "Pokémon" matches "pokemon"
CREATE EXTENSION IF NOT EXISTS citext;    -- case-insensitive emails

-- One schema per module (PLAN.md §3). A module only queries its own schema.
CREATE SCHEMA IF NOT EXISTS catalog;     -- products, offers, sellers, aliases
CREATE SCHEMA IF NOT EXISTS commerce;    -- orders, keys, payments
CREATE SCHEMA IF NOT EXISTS identity;    -- users, sessions
CREATE SCHEMA IF NOT EXISTS marketing;   -- homepage banners
CREATE SCHEMA IF NOT EXISTS promo;       -- deals
CREATE SCHEMA IF NOT EXISTS analytics;   -- sales counters for best sellers
CREATE SCHEMA IF NOT EXISTS homepage;    -- homepage layout
