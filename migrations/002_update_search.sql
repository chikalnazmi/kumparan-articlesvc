-- Menghapus Indeks Trigram
DROP INDEX IF EXISTS idx_articles_title_trgm;
DROP INDEX IF EXISTS idx_articles_body_trgm;

-- Mengapus Ekstensi pg_trm
DROP EXTENSION IF EXISTS pg_trgm;

-- Menambahkan kolom pencarian yang dibuat secara otomatis
ALTER TABLE articles
ADD COLUMN search_vector TSVECTOR
GENERATED ALWAYS AS (
    to_tsvector(
        'simple',
        coalesce(title, '') || ' ' || coalesce(body, '')
    )
) STORED;

-- Membuat indeks GIN untuk mempercepat pencarian Full-Text Search
CREATE INDEX idx_articles_search
ON articles USING GIN (search_vector);

-- Menghapus indeks nama author yang lama
DROP INDEX IF EXISTS idx_authors_name;

-- Membuat indeks nama author tanpa membedakan huruf besar dan kecil
CREATE INDEX idx_authors_name
ON authors (LOWER(name));