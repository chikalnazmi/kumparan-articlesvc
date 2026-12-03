# Kumparan Article Service

Layanan artikel sederhana (*lightweight article service*) yang saya buat sebagai bagian dari technical assessment Backend Engineer Kumparan. Proyek ini menggunakan Go dan PostgreSQL untuk menyediakan REST API dalam pengelolaan dan pengambilan data artikel.

## 1. Gambaran Umum

Aplikasi ini menyediakan dua fungsi utama, yaitu membuat artikel baru dan mengambil daftar artikel melalui REST API.

Fitur yang saya implementasikan meliputi:

- Membuat artikel baru dengan validasi data dan relasi penulis.
- Mengambil artikel berdasarkan urutan terbaru.
- Mencari artikel berdasarkan judul dan isi menggunakan PostgreSQL Full-Text Search.
- Memfilter artikel berdasarkan nama penulis.
- Menangani kondisi beberapa penulis memiliki nama yang sama.
- Menggunakan cursor-based pagination untuk pengambilan data secara bertahap.
- Menggunakan database index untuk membantu proses pencarian dan pengambilan artikel.

Saya menggunakan PostgreSQL sebagai database relasional dan `database/sql` untuk mengakses database dari Go, dengan pgx sebagai driver.

## 2. Teknologi yang Digunakan

| Komponen | Teknologi |
|---|---|
| Bahasa pemrograman | Go |
| Database | PostgreSQL 17 |
| Database driver | pgx v5 |
| Akses database | database/sql |
| Protokol API | REST |
| Pencarian artikel | PostgreSQL Full-Text Search |
| Containerization | Docker Compose |
| Automated testing | Go testing package |
| Manual testing | Postman dan PowerShell |

## 3. Struktur Proyek

```text
kumparan-articlesvc/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── database.go
│   ├── database/
│   │   └── postgres.go
│   ├── handler/
│   │   ├── article.go
│   │   └── article_test.go
│   └── repository/
│       └── article.go
├── migrations/
│   ├── 001_create_tables.sql
│   ├── 002_update_search.sql
│   └── scripts/
│       └── seed.sql
├── docs/
│   ├── benchmark/
│   │   ├── 01-unfiltered.txt
│   │   └── 02-large-author.txt
│   └── screenshots/
├── .gitignore
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

### Arsitektur aplikasi

Saya menggunakan pendekatan *layered architecture* agar setiap bagian aplikasi memiliki tanggung jawab yang jelas.

1. **Handler:** Menerima HTTP request, memeriksa input, melakukan validasi, dan mengembalikan HTTP response.
2. **Repository:** Menangani SQL query dan operasi pengambilan maupun penyimpanan data.
3. **Database:** Mengelola koneksi ke PostgreSQL, termasuk konfigurasi connection pool.
4. **Config:** Membaca konfigurasi aplikasi melalui environment variable.

Alur pemrosesan request:

`HTTP Request → Handler → Repository → PostgreSQL`

Pembagian ini saya pilih agar logika HTTP tidak bercampur langsung dengan query database. Dengan begitu, proses validasi request dan pengelolaan data dapat dipisahkan sehingga lebih mudah diperiksa dan dikembangkan.

## 4. Perancangan Database

Database terdiri dari dua tabel utama, yaitu `authors` dan `articles`.

### Tabel authors

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| id | TEXT | Primary key |
| name | TEXT | Nama penulis |

### Tabel articles

| Kolom | Tipe Data | Keterangan |
|---|---|---|
| id | TEXT | Primary key |
| author_id | TEXT | Foreign key yang mengacu pada authors.id |
| title | TEXT | Judul artikel |
| body | TEXT | Isi artikel |
| created_at | TIMESTAMPTZ | Waktu pembuatan artikel |
| search_vector | TSVECTOR | Kolom pencarian yang dihasilkan secara otomatis |

Saya memisahkan data penulis dan artikel ke dalam dua tabel agar informasi penulis tidak perlu disimpan berulang kali pada setiap artikel. Relasi keduanya menggunakan `author_id` sebagai foreign key.

Kolom `search_vector` menggunakan PostgreSQL Generated Column. Nilainya berasal dari gabungan judul dan isi artikel dengan konfigurasi pencarian `simple`.

Dengan cara ini, nilai pencarian akan diperbarui secara otomatis ketika judul atau isi artikel berubah. Aplikasi tidak perlu melakukan sinkronisasi kolom pencarian secara terpisah.

### Database Index

| Nama Index | Kolom | Tujuan |
|---|---|---|
| articles_pkey | articles.id | Identifikasi unik artikel |
| authors_pkey | authors.id | Identifikasi unik penulis |
| idx_articles_created_at | created_at DESC, id DESC | Pengambilan artikel terbaru dan pagination |
| idx_articles_author_created_at | author_id, created_at DESC, id DESC | Pengambilan artikel berdasarkan ID penulis |
| idx_authors_name | LOWER(name) | Pencarian nama penulis tanpa membedakan huruf besar dan kecil |
| idx_articles_search | search_vector (GIN) | Pencarian teks lengkap |

Index saya tentukan berdasarkan pola query yang digunakan aplikasi. Misalnya, pengambilan artikel terbaru membutuhkan pengurutan berdasarkan waktu dan ID, sedangkan filter penulis membutuhkan pencarian berdasarkan nama dan relasi ke artikel.

Saya juga menyediakan GIN index pada `search_vector` untuk mendukung Full-Text Search. Namun, keberadaan index tidak berarti PostgreSQL akan selalu menggunakannya. Pemilihan index tetap ditentukan oleh query planner berdasarkan perkiraan biaya eksekusi.

## 5. Keputusan Teknis dan Pertimbangannya

Pada bagian ini saya menjelaskan beberapa pendekatan yang dipilih selama pengerjaan, termasuk alasan penggunaannya dan hal yang masih menjadi keterbatasan implementasi.

### 5.1 Pengambilan artikel dan pagination

Artikel diurutkan berdasarkan `created_at DESC, id DESC`, sehingga artikel terbaru ditampilkan terlebih dahulu.

Saya memilih **keyset pagination** atau cursor-based pagination dibandingkan OFFSET pagination. Pertimbangannya adalah pengambilan data dilakukan berdasarkan posisi artikel terakhir pada halaman sebelumnya, bukan dengan melewati sejumlah baris dari awal.

Cursor menyimpan nilai `created_at` dan `id` dari artikel terakhir, kemudian dienkode menggunakan Base64 URL encoding.

Untuk mengambil halaman berikutnya, aplikasi menggunakan kondisi:

```sql
(a.created_at, a.id) < ($1, $2)
```

Saya menggunakan dua kolom sebagai penentu urutan karena timestamp saja belum tentu unik. Penambahan ID membantu menjaga urutan tetap konsisten ketika beberapa artikel memiliki timestamp yang sama.

Aplikasi mengambil data sebanyak `limit + 1`. Satu baris tambahan digunakan untuk mengetahui apakah masih ada halaman berikutnya. Baris tambahan tersebut tidak disertakan dalam data yang dikembalikan kepada pengguna.

Ketentuan pagination:

- Default limit: 20 artikel.
- Maksimum limit: 100 artikel.
- Cursor dikirim melalui parameter `cursor`.

### 5.2 Filter berdasarkan nama penulis

Sesuai kebutuhan data, nama penulis tidak selalu unik. Beberapa penulis dapat memiliki nama yang sama, tetapi masing-masing mempunyai ID berbeda.

Karena itu, saya tidak menggunakan nama penulis sebagai identitas unik. Aplikasi menggunakan `EXISTS` untuk memeriksa relasi penulis dengan artikel dan `LOWER()` untuk membandingkan nama tanpa membedakan huruf besar dan kecil.

Contoh query:

```sql
AND EXISTS (
    SELECT 1
    FROM authors au
    WHERE au.id = a.author_id
      AND LOWER(au.name) = LOWER($1)
)
```

Dengan pendekatan ini, artikel dari seluruh penulis yang memiliki nama sesuai akan dikembalikan, bukan hanya artikel dari satu ID penulis.

### 5.3 Pencarian artikel

Pencarian artikel menggunakan PostgreSQL Full-Text Search dengan konfigurasi `simple`.

```sql
search_vector @@ plainto_tsquery('simple', $1)
```

Saya memilih pendekatan bawaan PostgreSQL agar pencarian dapat dilakukan langsung di database tanpa menambahkan layanan pencarian eksternal.

Konfigurasi `simple` digunakan karena dataset dapat berisi artikel berbahasa Indonesia, Inggris, maupun gabungan keduanya, sementara informasi bahasa artikel tidak disimpan secara khusus.

Konfigurasi ini melakukan pemrosesan token tanpa stemming berbasis bahasa. Artinya, pencarian dapat mencocokkan token, tetapi belum menangani variasi kata melalui stemming atau pencarian semantik.

### 5.4 Connection Pooling

Aplikasi menggunakan `database/sql` dengan driver pgx untuk mengelola koneksi database.

Konfigurasi awal connection pool:

- Maksimum koneksi terbuka: 25.
- Maksimum koneksi idle: 10.
- Masa hidup maksimum koneksi: 30 menit.

Saya menggunakan connection pooling agar aplikasi tidak perlu membuat koneksi database baru untuk setiap request.

Nilai tersebut merupakan konfigurasi awal untuk kebutuhan assessment. Penyesuaian lebih lanjut tetap perlu dilakukan berdasarkan hasil pengukuran beban kerja dan kapasitas database pada lingkungan produksi.

### 5.5 Penanganan nama penulis duplikat

Nama penulis tidak digunakan sebagai identitas unik. Aplikasi mencari seluruh record penulis yang memiliki nama sesuai, kemudian mengambil artikel berdasarkan masing-masing ID penulis.

Saya mempertahankan pendekatan ini karena memfilter berdasarkan satu ID saja tidak akan mencakup seluruh artikel ketika terdapat beberapa penulis dengan nama yang sama.

### 5.6 Strategi caching

Implementasi ini belum menggunakan cache eksternal seperti Redis.

Saya memilih untuk memprioritaskan database indexing, connection pooling, dan analisis query plan terlebih dahulu. Pertimbangannya, optimasi sebaiknya didasarkan pada hasil pengukuran, bukan menambahkan komponen baru tanpa mengetahui kebutuhan sebenarnya.

Cache dapat dipertimbangkan pada tahap berikutnya apabila hasil pengukuran menunjukkan adanya kebutuhan untuk mengurangi beban query berulang.

## 6. Menjalankan Aplikasi

### Prasyarat

Pastikan perangkat telah memiliki:

- Go.
- Docker Desktop.
- Git.

### 6.1 Menjalankan PostgreSQL

Jalankan perintah berikut dari direktori proyek:

```powershell
docker compose up -d
```

Periksa status container:

```powershell
docker ps
```

### 6.2 Menjalankan database migration

Migration dijalankan secara berurutan.

Migration pertama membuat tabel dan index dasar:

```powershell
Get-Content -Raw migrations/001_create_tables.sql |
    docker exec -i kumparan-articlesvc-db psql -U postgres -d articlesvc
```

Migration kedua mengatur kolom pencarian dan index terkait:

```powershell
Get-Content -Raw migrations/002_update_search.sql |
    docker exec -i kumparan-articlesvc-db psql -U postgres -d articlesvc
```

Migration ini ditujukan untuk database yang belum memiliki struktur tersebut. Pada database yang sudah pernah menjalankan migration, periksa kondisi tabel dan index terlebih dahulu sebelum menjalankannya kembali.

### 6.3 Mengisi data awal

Jalankan seed script untuk menghasilkan dataset artikel dan penulis:

```powershell
Get-Content -Raw migrations/scripts/seed.sql |
    docker exec -i kumparan-articlesvc-db psql -U postgres -d articlesvc
```

Seed script menggunakan `ON CONFLICT (id) DO NOTHING` agar record dengan ID yang sudah tersedia tidak menyebabkan konflik primary key ketika script dijalankan kembali.

Script juga menggunakan transaksi dan diakhiri dengan `ANALYZE` untuk membantu PostgreSQL memperbarui statistik tabel yang digunakan query planner.

### 6.4 Mengatur koneksi database

Aplikasi membaca konfigurasi koneksi melalui environment variable `DATABASE_URL`.

Contoh konfigurasi di PowerShell:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/articlesvc?sslmode=disable"
```

Jika environment variable tidak diatur, aplikasi menggunakan konfigurasi koneksi lokal yang tersedia di `internal/config/database.go`.

### 6.5 Menjalankan API

```powershell
go run ./cmd/api
```

API dapat diakses melalui:

`http://localhost:8080`

Periksa status aplikasi menggunakan endpoint:

```http
GET /health
```

Respons yang diharapkan:

```text
OK
```

## 7. Dokumentasi API

### 7.1 POST /articles

Endpoint untuk membuat artikel baru.

**Request Body:**

```json
{
  "id": "article-001",
  "author_id": "author-001",
  "title": "Belajar Backend Development",
  "body": "Artikel ini membahas pengembangan backend menggunakan Go dan PostgreSQL."
}
```

**Respons berhasil: HTTP 201 Created**

```json
{
  "id": "article-001",
  "author_id": "author-001",
  "title": "Belajar Backend Development",
  "body": "Artikel ini membahas pengembangan backend menggunakan Go dan PostgreSQL.",
  "created_at": "2026-12-03T02:13:49.483427+07:00"
}
```

**Kemungkinan respons error:**

| HTTP Status | Keterangan |
|---|---|
| 400 Bad Request | Format JSON tidak valid, field wajib tidak diisi, atau penulis tidak ditemukan |
| 409 Conflict | ID artikel sudah digunakan |
| 500 Internal Server Error | Terjadi kesalahan pada server atau database |

### 7.2 GET /articles

Endpoint untuk mengambil daftar artikel berdasarkan urutan terbaru.

**Parameter query opsional:**

| Parameter | Keterangan | Default |
|---|---|---|
| query | Mencari kata pada judul dan isi artikel | Tidak ada |
| author | Memfilter berdasarkan nama penulis | Tidak ada |
| limit | Jumlah artikel yang dikembalikan | 20 |
| cursor | Penanda posisi untuk mengambil halaman berikutnya | Tidak ada |

**Contoh penggunaan:**

Mengambil seluruh artikel:

```http
GET /articles
```

Mencari artikel berdasarkan kata kunci:

```http
GET /articles?query=PostgreSQL
```

Memfilter berdasarkan nama penulis:

```http
GET /articles?author=Chikal%20Test
```

Mengatur jumlah artikel:

```http
GET /articles?limit=2
```

Mengambil halaman berikutnya:

```http
GET /articles?limit=2&cursor={next_cursor}
```

**Respons berhasil: HTTP 200 OK**

```json
{
  "data": [
    {
      "id": "article-001",
      "author_id": "author-001",
      "title": "Belajar Backend Development",
      "body": "Artikel ini membahas pengembangan backend menggunakan Go dan PostgreSQL.",
      "created_at": "2026-12-03T02:13:49.483427+07:00"
    }
  ],
  "has_more": false
}
```

Jika masih terdapat halaman berikutnya, respons akan menyertakan nilai `next_cursor`.

## 8. Pengujian

Saya melakukan pengujian melalui dua pendekatan, yaitu automated testing menggunakan Go testing package dan manual testing menggunakan Postman.

### 8.1 Automated Testing

Proyek menyediakan integration test pada package handler yang terhubung langsung dengan database PostgreSQL.

Atur koneksi database untuk pengujian:

```powershell
$env:TEST_DATABASE_URL = "postgres://postgres:postgres@localhost:5432/articlesvc?sslmode=disable"
```

Jalankan seluruh pengujian:

```powershell
go test ./... -count=1 -v
```

Hasil pengujian terakhir menunjukkan seluruh empat test berhasil dijalankan.

| Nama Test | Skenario | Hasil yang Diharapkan |
|---|---|---|
| TestCreateArticle | Membuat artikel valid | HTTP 201 |
| TestCreateArticleDuplicateID | Membuat artikel dengan ID yang sudah digunakan | HTTP 409 |
| TestListArticlesByAuthor | Mengambil artikel berdasarkan nama penulis | HTTP 200 dan artikel sesuai |
| TestListArticlesInvalidCursor | Menggunakan cursor yang tidak valid | HTTP 400 |

Pengujian membuat data penulis dan artikel khusus, kemudian membersihkannya setelah test selesai.

**Bukti automated testing:**

![Automated Test](docs/screenshots/Automated%20Test.png)

### 8.2 Manual Testing

Saya menggunakan Postman untuk menguji endpoint dan memeriksa respons API secara langsung.

Skenario yang diperiksa meliputi:

- Pembuatan artikel berhasil.
- Penanganan ID artikel duplikat.
- Pengambilan seluruh artikel.
- Pencarian artikel berdasarkan kata kunci.
- Filter nama penulis tanpa membedakan huruf besar dan kecil.
- Pengambilan artikel dari beberapa penulis dengan nama sama.
- Cursor pagination pada halaman berikutnya.
- Penanganan cursor yang tidak valid.

**Dokumentasi hasil pengujian:**

**Pembuatan artikel**

![Create Article](docs/screenshots/Create%20Article.png)

**Pengambilan seluruh artikel**

![Get All Articles](docs/screenshots/Get%20All%20Articles.png)

**Pencarian artikel**

![Search Article](docs/screenshots/Search%20Article.png)

**Filter berdasarkan penulis**

![Filter Articles by Author](docs/screenshots/Filter%20Articles%20by%20Author.png)

**Pagination**

![Pagination](docs/screenshots/Pagination.png)

**Penanganan duplikasi artikel**

![Duplicate Articles](docs/screenshots/Duplicate%20Articles.png)

**Validasi cursor**

![Test Invalid Cursor](docs/screenshots/Test%20Invalid%20Cursor.png)

## 9. Dataset Pengujian

Untuk menguji query pada jumlah data yang lebih besar, saya menggunakan seed script `migrations/scripts/seed.sql` untuk menghasilkan dataset artikel dan penulis.

Hasil pengisian dataset:

| Karakteristik Dataset | Jumlah |
|---|---:|
| Total artikel | 1.000.004 |
| Total penulis | 70.004 |
| Artikel dari akun sindikasi | 300.000 |
| Artikel dari penulis long-tail | 700.000 |
| Jumlah penulis long-tail | 70.000 |
| Artikel per penulis long-tail | 10 |
| Penulis dengan nama duplikat | 10 |

Dataset mencakup artikel berbahasa Indonesia, Inggris, serta campuran keduanya.

Akun sindikasi memiliki sekitar 30% dari total artikel yang dihasilkan, sesuai dengan distribusi data yang dijelaskan dalam assessment.

Untuk memeriksa jumlah data:

```sql
SELECT COUNT(*) AS total_articles FROM articles;

SELECT COUNT(*) AS total_authors FROM authors;
```

Saya menggunakan distribusi data yang berbeda antara akun sindikasi dan penulis long-tail agar dapat melihat bagaimana jumlah artikel yang dimiliki seorang penulis memengaruhi performa query.

## 10. Analisis Query Plan dan Performa

Saya menggunakan `EXPLAIN (ANALYZE, BUFFERS)` untuk melihat bagaimana PostgreSQL menjalankan query, index yang dipilih, jumlah baris yang diproses, serta waktu eksekusinya.

Benchmark dilakukan pada database lokal yang berjalan melalui Docker.

### 10.1 Lingkungan Benchmark

| Komponen | Spesifikasi |
|---|---|
| Perangkat | HP Victus by HP Gaming Laptop 15-fa0xxx |
| Prosesor | 12th Gen Intel Core i5-12500H |
| Core prosesor | 12 core / 16 logical processors |
| RAM | 7,68 GB berdasarkan deteksi Windows |
| Sistem operasi | Microsoft Windows 10.0.26200 |
| Database | PostgreSQL 17 |
| Dataset | 1.000.004 artikel dan 70.004 penulis |

Hasil berikut merupakan benchmark lokal, bukan pengujian kapasitas produksi pada skala penuh. Waktu eksekusi juga dapat berubah bergantung pada kondisi database, cache, dan aktivitas perangkat saat pengujian dilakukan.

### 10.2 Pengambilan Artikel Tanpa Filter

**Query:**

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, author_id, title, body, created_at
FROM articles
ORDER BY created_at DESC, id DESC
LIMIT 20;
```

**Raw Query Plan:**

```text
Limit  (cost=0.42..4.32 rows=20 width=136) (actual time=4.980..32.787 rows=20 loops=1)
  Buffers: shared hit=19 read=4
  ->  Index Scan using idx_articles_created_at on articles  (cost=0.42..194864.92 rows=999851 width=136) (actual time=4.954..32.745 rows=20 loops=1)
        Buffers: shared hit=19 read=4
Planning:
  Buffers: shared hit=145
Planning Time: 41.584 ms
Execution Time: 36.686 ms
```

**Analisis:**

PostgreSQL menggunakan `idx_articles_created_at` untuk mengambil artikel terbaru. Index tersebut sudah menyediakan urutan data yang dibutuhkan sehingga database tidak memerlukan operasi sort tambahan.

Query berhasil mengembalikan 20 artikel.

### 10.3 Filter Penulis dengan Jumlah Artikel Besar

Skenario ini menggunakan akun sindikasi yang memiliki 300.000 artikel.

**Query:**

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at
FROM articles a
WHERE EXISTS (
    SELECT 1
    FROM authors au
    WHERE au.id = a.author_id
      AND LOWER(au.name) = LOWER('Syndication Media')
)
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20;
```

**Raw Query Plan:**

```text
Limit  (cost=99.81..99.85 rows=14 width=136) (actual time=4497.851..4497.896 rows=20 loops=1)
  Buffers: shared hit=10 read=16443
  ->  Sort  (cost=99.81..99.85 rows=14 width=136) (actual time=4497.835..4497.878 rows=20 loops=1)
        Sort Key: a.created_at DESC, a.id DESC
        Sort Method: top-N heapsort  Memory: 30kB
        Buffers: shared hit=10 read=16443
        ->  Nested Loop  (cost=0.84..99.55 rows=14 width=136) (actual time=8.711..4403.170 rows=300000 loops=1)
              Buffers: shared hit=4 read=16443
              ->  Index Scan using idx_authors_name on authors au  (cost=0.42..8.44 rows=1 width=14) (actual time=4.609..4.651 rows=1 loops=1)
                    Index Cond: (lower(name) = 'syndication media'::text)
                    Buffers: shared hit=1 read=3
              ->  Index Scan using idx_articles_author_created_at on articles a  (cost=0.42..90.85 rows=26 width=136) (actual time=3.359..4334.793 rows=300000 loops=1)
                    Index Cond: (author_id = au.id)
                    Buffers: shared hit=3 read=16440
Planning:
  Buffers: shared hit=233 read=8 dirtied=2
Planning Time: 65.067 ms
Execution Time: 4498.939 ms
```

**Analisis:**

PostgreSQL menggunakan index nama penulis untuk menemukan akun sindikasi, kemudian menggunakan composite index pada tabel artikel untuk mengambil artikel berdasarkan ID penulis.

Namun, karena penulis tersebut memiliki 300.000 artikel, database tetap harus memproses seluruh baris yang cocok sebelum melakukan top-N sort untuk memenuhi urutan dan limit yang diminta.

Dari hasil ini, saya melihat bahwa penggunaan index saja belum tentu membuat query menjadi cepat. Distribusi data juga berpengaruh. Ketika satu penulis memiliki jumlah artikel jauh lebih banyak daripada penulis lainnya, proses pengambilan dan pengurutan data tetap membutuhkan waktu yang cukup tinggi.

### 10.4 Filter Penulis dengan Jumlah Artikel Kecil

Skenario ini menggunakan penulis long-tail yang memiliki 10 artikel.

**Query:**

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at
FROM articles a
WHERE EXISTS (
    SELECT 1
    FROM authors au
    WHERE au.id = a.author_id
      AND LOWER(au.name) = LOWER('Author 70000')
)
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20;
```

**Raw Query Plan:**

```text
Limit  (cost=99.81..99.85 rows=14 width=136) (actual time=3.206..3.232 rows=10 loops=1)
  Buffers: shared hit=18 read=5
  ->  Sort  (cost=99.81..99.85 rows=14 width=136) (actual time=3.183..3.208 rows=10 loops=1)
        Sort Key: a.created_at DESC, a.id DESC
        Sort Method: quicksort  Memory: 27kB
        Buffers: shared hit=18 read=5
        ->  Nested Loop  (cost=0.84..99.55 rows=14 width=136) (actual time=2.070..2.939 rows=10 loops=1)
              Buffers: shared hit=12 read=5
              ->  Index Scan using idx_authors_name on authors au  (cost=0.42..8.44 rows=1 width=14) (actual time=1.670..1.694 rows=1 loops=1)
                    Index Cond: (lower(name) = 'author 70000'::text)
                    Buffers: shared hit=1 read=3
              ->  Index Scan using idx_articles_author_created_at on articles a (cost=0.42..90.85 rows=26 width=136) (actual time=0.370..1.210 rows=10 loops=1)
                    Index Cond: (author_id = au.id)
                    Buffers: shared hit=11 read=2
Planning:
  Buffers: shared hit=235 read=5
Planning Time: 13.487 ms
Execution Time: 3.662 ms
```

**Analisis:**

Query menggunakan index nama penulis dan composite index pada tabel artikel.

Berbeda dengan akun sindikasi, penulis long-tail hanya memiliki 10 artikel. Jumlah baris yang perlu diproses jauh lebih sedikit sehingga waktu eksekusinya juga lebih rendah.

Perbandingan kedua skenario ini membantu saya memahami bahwa distribusi artikel per penulis dapat memengaruhi performa query, meskipun keduanya menggunakan index yang sama.

### 10.5 Pencarian Artikel Berdasarkan Kata Kunci

**Query:**

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, author_id, title, body, created_at
FROM articles
WHERE search_vector @@ plainto_tsquery('simple', 'performance')
ORDER BY created_at DESC, id DESC
LIMIT 20;
```

**Raw Query Plan:**

```text
Limit  (cost=0.42..20.07 rows=20 width=136) (actual time=5.860..6.063 rows=20 loops=1)
  Buffers: shared hit=81 read=4
  ->  Index Scan using idx_articles_created_at on articles  (cost=0.42..197364.55 rows=200903 width=136) (actual time=5.858..6.058 rows=20 loops=1)
        Filter: (search_vector @@ '''performance'''::tsquery)
        Rows Removed by Filter: 62
        Buffers: shared hit=81 read=4
Planning:
  Buffers: shared hit=155 read=16
Planning Time: 26.880 ms
Execution Time: 6.134 ms
```

**Analisis:**

Pada eksekusi ini, PostgreSQL memilih chronological index `idx_articles_created_at` dan menerapkan kondisi Full-Text Search sebagai filter.

Database menemukan 20 artikel yang cocok setelah melewati 62 baris yang tidak sesuai.

Walaupun GIN index tersedia untuk pencarian teks, PostgreSQL tidak selalu memilihnya. Pada skenario ini, membaca artikel terbaru secara berurutan dinilai lebih efisien untuk memenuhi kebutuhan pengurutan dan limit.

Dari hasil tersebut, saya memahami bahwa index yang tersedia tidak otomatis digunakan pada setiap query. Keputusan pemilihan index tetap mengikuti estimasi biaya dari query planner.

### 10.6 Ringkasan Hasil Benchmark

| Skenario | Baris Dikembalikan | Execution Time |
|---|---:|---:|
| Pengambilan artikel tanpa filter | 20 | 36,686 ms |
| Filter penulis dengan artikel besar | 20 | 4.498,939 ms |
| Filter penulis long-tail | 10 | 3,662 ms |
| Pencarian berdasarkan kata kunci | 20 | 6,134 ms |

Hasil benchmark menunjukkan bahwa performa query dipengaruhi oleh distribusi dan selektivitas data. Skenario filter penulis dengan jumlah artikel besar menjadi bottleneck utama yang teramati dalam pengujian lokal ini.

Saya menggunakan hasil ini sebagai bahan evaluasi, bukan sebagai klaim bahwa seluruh query sudah optimal. Masih ada ruang untuk mengevaluasi strategi query lain, terutama untuk data dengan distribusi artikel yang sangat timpang.

## 11. Penggunaan AI dan Proses Pengerjaan

Salah satu hal yang perlu saya jelaskan adalah bahwa sebelum mengerjakan assessment ini, saya belum pernah menggunakan Go dalam proyek sebelumnya. Pengalaman saya lebih banyak berada pada pengembangan aplikasi menggunakan PHP dan Laravel.

Karena itu, selama pengerjaan saya menggunakan AI secara cukup intensif, mulai dari memahami struktur proyek Go, mempelajari penggunaan package, menyusun implementasi awal, membaca error, hingga memahami hasil query plan.

Bantuan AI yang saya gunakan antara lain:

- Memahami dasar Go dan struktur proyek backend.
- Membantu menyusun implementasi awal handler, repository, dan koneksi database.
- Mendiskusikan alternatif desain database dan query SQL.
- Memahami penggunaan PostgreSQL indexing, Full-Text Search, dan cursor pagination.
- Membantu membaca hasil `EXPLAIN (ANALYZE, BUFFERS)`.
- Membantu proses debugging dan menyusun automated test.
- Membantu menyusun dokumentasi teknis.

Saya tidak ingin menyampaikan bahwa seluruh kode ditulis secara mandiri tanpa bantuan AI, karena memang bukan itu proses yang terjadi. AI menjadi alat bantu belajar dan implementasi yang cukup besar selama assessment ini.

Namun, saya tetap terlibat dalam menentukan pendekatan yang digunakan, membandingkan alternatif, menjalankan aplikasi di lingkungan lokal, memeriksa hasil query, melakukan pengujian melalui Postman, serta mengevaluasi apakah implementasi sudah sesuai dengan kebutuhan assessment.

Beberapa keputusan yang saya ambil selama pengerjaan antara lain:

- Memisahkan handler dan repository agar tanggung jawab pemrosesan request dan query database tidak bercampur.
- Menggunakan PostgreSQL sebagai database utama dan tidak menambahkan ORM.
- Memilih cursor-based pagination dengan kombinasi `created_at` dan `id`.
- Menggunakan `EXISTS` agar filter nama penulis tetap mencakup beberapa penulis dengan nama yang sama.
- Menggunakan Full-Text Search bawaan PostgreSQL dengan konfigurasi `simple`.
- Tidak menambahkan Redis sebelum ada hasil pengukuran yang menunjukkan kebutuhan caching.
- Menggunakan hasil benchmark untuk mengidentifikasi query yang masih membutuhkan evaluasi.

### Contoh Kesalahan dari Saran AI

**Konteks:** Pengujian endpoint pembuatan artikel (`POST /articles`) menggunakan Postman.

**Saran awal AI:** AI menyarankan penggunaan `author_id` berupa `postman-author-001` sebagai data pengujian.

**Masalah yang ditemukan:** Ketika request dikirim, API mengembalikan HTTP 400 dengan pesan `Author tidak ditemukan`. Setelah diperiksa, ID tersebut ternyata tidak terdaftar pada tabel `authors`.

**Proses verifikasi:** Saya memeriksa data penulis yang tersedia melalui query:

```sql
SELECT id, name FROM authors LIMIT 10;
```

Dari hasil pemeriksaan, ditemukan ID penulis yang valid, yaitu `author-001`.

**Perbaikan:** Saya menggunakan `author-001` pada request berikutnya sehingga proses pembuatan artikel dapat dilanjutkan.

**Pembelajaran:** Data pengujian yang disarankan AI tidak dapat langsung diasumsikan tersedia di database. Saya perlu memeriksa data aktual dan memastikan foreign key yang digunakan memang terdaftar sebelum mengirim request.

**Dokumentasi kejadian:**

![AI Failure](docs/screenshots/%5BAI%20Failure%5D%20Error%20Create%20Article.png)

![Error Response](docs/screenshots/%5BError%5D%20Create%20Article.png)

![Solution](docs/screenshots/%5BSolution%5D%20Error%20Create%20Article.png)

## 12. Keterbatasan dan Pengembangan Selanjutnya

Implementasi ini berfokus pada pemenuhan kebutuhan assessment dan pengukuran performa awal pada lingkungan lokal.

Beberapa keterbatasan yang saya temukan:

- Benchmark menggunakan sekitar satu juta artikel dan belum mencapai skala produksi sebesar 50 juta artikel.
- Filter penulis dengan jumlah artikel sangat besar masih memiliki waktu eksekusi yang tinggi.
- Full-Text Search menggunakan konfigurasi `simple`, sehingga belum mendukung stemming berbasis bahasa maupun pencarian semantik.
- Belum menggunakan cache eksternal.
- ID artikel duplikat menghasilkan HTTP 409; mekanisme idempotency key terpisah belum diimplementasikan.
- Automated test saat ini mencakup perilaku utama handler, belum mencakup seluruh kemungkinan error maupun skenario konkurensi.
- Graceful shutdown, observability lanjutan, dan load testing masih dapat dikembangkan lebih lanjut.

Pengembangan berikutnya dapat mencakup evaluasi strategi query alternatif untuk penulis dengan distribusi artikel yang timpang, partitioning atau sharding untuk skala data lebih besar, load testing pada trafik bersamaan, serta penerapan caching berdasarkan hasil pengukuran.

## 13. Repository Git

Repository proyek:

https://github.com/chikalnazmi/kumparan-articlesvc

Riwayat commit dipertahankan secara bertahap untuk memperlihatkan proses dan tahapan pengerjaan proyek.

---

**Catatan:** Seluruh hasil benchmark dalam dokumen ini menggambarkan implementasi dan lingkungan pengujian lokal. Hasil tersebut bukan jaminan performa aplikasi pada skala produksi.