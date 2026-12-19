-- Where a product's cover image is. For now every cover is a placeholder drawn
-- by GET /api/covers/{slug}.svg; real art later only means changing the URL.
ALTER TABLE catalog.products ADD COLUMN cover_url text;
UPDATE catalog.products SET cover_url = '/api/covers/' || slug || '.svg';
ALTER TABLE catalog.products ALTER COLUMN cover_url SET NOT NULL;
