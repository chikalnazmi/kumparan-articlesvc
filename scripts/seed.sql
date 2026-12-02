
-- Memulai transaksi agar proses seed dapat dibatalkan jika terjadi kegagalan
BEGIN;

-- Membuat author utama dengan 30% dari target artikel
INSERT INTO authors (id, name)
VALUES ('author-syndication', 'Syndication Media')
ON CONFLICT (id) DO NOTHING;

-- Membuat 70.000 author long-tail
INSERT INTO authors (id, name)
SELECT
    'author-' || LPAD(i::TEXT, 6, '0'),
    CASE
        -- Membuat beberapa author berbeda memiliki nama yang sama
        WHEN i <= 10 THEN 'Duplicate Author'
        ELSE 'Author ' || i
    END
FROM generate_series(1, 70000) AS i
ON CONFLICT (id) DO NOTHING;

-- Membuat 300.000 artikel dari author utama
INSERT INTO articles (id, author_id, title, body, created_at)
SELECT
    'syndication-' || i,
    'author-syndication',
    CASE
        WHEN i % 3 = 0 THEN 'Teknologi dan perkembangan media digital'
        WHEN i % 3 = 1 THEN 'Modern technology and digital media'
        ELSE 'Teknologi modern for digital media'
    END,
    CASE
        WHEN i % 3 = 0 THEN
            'Artikel ini membahas perkembangan teknologi, media, dan database.'
        WHEN i % 3 = 1 THEN
            'This article discusses technology, media, and database performance.'
        ELSE
            'Pembahasan tentang database performance dan perkembangan teknologi.'
    END,
    NOW() - (i || ' seconds')::INTERVAL
FROM generate_series(1, 300000) AS i
ON CONFLICT (id) DO NOTHING;

-- Membuat 700.000 artikel dari 70.000 author long-tail
INSERT INTO articles (id, author_id, title, body, created_at)
SELECT
    'article-' || LPAD(author_num::TEXT, 6, '0')
        || '-' || article_num,
    'author-' || LPAD(author_num::TEXT, 6, '0'),
    CASE
        WHEN article_num % 3 = 0 THEN 'Belajar teknologi database'
        WHEN article_num % 3 = 1 THEN 'Learning modern database systems'
        ELSE 'Sistem database untuk modern applications'
    END,
    CASE
        WHEN article_num % 3 = 0 THEN
            'Artikel ini membahas teknologi database dan pengelolaan data.'
        WHEN article_num % 3 = 1 THEN
            'This article explains database systems and data management.'
        ELSE
            'Pembahasan modern database systems untuk pengelolaan data.'
    END,
    NOW() - ((author_num * 10 + article_num) || ' seconds')::INTERVAL
FROM generate_series(1, 70000) AS author_num
CROSS JOIN generate_series(1, 10) AS article_num
ON CONFLICT (id) DO NOTHING;

-- Memperbarui statistik agar PostgreSQL dapat memilih indeks yang sesuai
ANALYZE authors;
ANALYZE articles;

-- Menyimpan seluruh perubahan seed
COMMIT;
