-- The form in which titles and searches are compared: no accents, lower case, no
-- apostrophes. "Pokémon" → "pokemon", "Baldur's Gate" → "baldurs gate".
-- A generated column needs an IMMUTABLE function. unaccent() isn't marked as one,
-- because its dictionary could be changed; we never change it.
CREATE FUNCTION catalog.search_text(input text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
AS $$ SELECT replace(lower(public.unaccent('public.unaccent', input)), '''', '') $$;

-- Postgres fills search_title itself, so it can never differ from the title.
ALTER TABLE catalog.products
    ADD COLUMN description  text NOT NULL DEFAULT '',
    ADD COLUMN search_title text GENERATED ALWAYS AS (catalog.search_text(title)) STORED;

-- Lets Postgres find similar titles without comparing every one of them.
CREATE INDEX products_search_title_idx ON catalog.products USING gin (search_title public.gin_trgm_ops);

-- Names people use that don't look like the title: "gta 5", "rdr2".
-- They are stored already in search_text form.
CREATE TABLE catalog.product_aliases (
    product_id bigint NOT NULL REFERENCES catalog.products (id),
    alias      text NOT NULL CHECK (alias <> '' AND alias = catalog.search_text(alias)),
    PRIMARY KEY (product_id, alias)
);
