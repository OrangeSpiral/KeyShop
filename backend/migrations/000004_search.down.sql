DROP TABLE catalog.product_aliases;
DROP INDEX catalog.products_search_title_idx;
ALTER TABLE catalog.products DROP COLUMN search_title, DROP COLUMN description;
DROP FUNCTION catalog.search_text(text);
