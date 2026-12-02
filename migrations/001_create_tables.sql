CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE authors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE articles (
    id TEXT PRIMARY KEY,
    author_id TEXT NOT NULL REFERENCES authors(id),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index untuk daftar artikel terbaru dan keyset pagination
CREATE INDEX idx_articles_created_at
ON articles (created_at DESC, id DESC);

-- Index untuk filter author sekaligus urutan terbaru
CREATE INDEX idx_articles_author_created_at
ON articles (author_id, created_at DESC, id DESC);

-- Nama author boleh duplikat
CREATE INDEX idx_authors_name
ON authors (name);

-- Pencarian substring pada konten Indonesia dan Inggris
CREATE INDEX idx_articles_title_trgm
ON articles USING GIN (title gin_trgm_ops);

CREATE INDEX idx_articles_body_trgm
ON articles USING GIN (body gin_trgm_ops);
