# Database Setup

Direktori ini berisi file SQL untuk setup database aplikasi Kelontong API.

## File yang Tersedia

- `schema.sql` - Schema PostgreSQL (tabel, index, trigger)
- `mysql_schema.sql` - Schema MySQL (alternatif)
- `seed.sql` - Data sample untuk testing
- `setup.sh` - Script otomatis setup PostgreSQL

## Setup PostgreSQL (Recommended)

### 1. Manual Setup

```bash
# Buat database
createdb kelontong_db

# Jalankan schema
psql -d kelontong_db -f database/schema.sql

# Insert data sample
psql -d kelontong_db -f database/seed.sql
```

### 2. Otomatis dengan Script

```bash
cd database
./setup.sh
```

### 3. Menggunakan Docker

```bash
# Start PostgreSQL dengan Docker Compose
docker-compose up postgres -d

# Tunggu beberapa detik, lalu setup database
cd database
./setup.sh
```

## Setup MySQL (Alternative)

```bash
# Login ke MySQL
mysql -u root -p

# Jalankan schema
source database/mysql_schema.sql;

# Insert data sample
source database/seed.sql;
```

## Struktur Database

### Tables

1. **products**
   - id (Primary Key)
   - name, barcode (Unique)
   - price, cost, stock, min_stock
   - category, description
   - timestamps

2. **transactions**
   - id (Primary Key)
   - type (sale/purchase)
   - total_amount, date
   - timestamps

3. **transaction_details**
   - id (Primary Key)
   - transaction_id (FK), product_id (FK)
   - quantity, unit_price, subtotal
   - timestamps

### Sample Data

- 10 produk sample (Indomie, Aqua, Beras, dll)
- 2 transaksi pembelian
- 3 transaksi penjualan
- Detail transaksi lengkap

## Environment Variables

Pastikan file `.env` sudah dikonfigurasi:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=kelontong_db
DB_SSLMODE=disable
```

## Verifikasi Setup

Setelah setup, jalankan aplikasi dan test endpoint:

```bash
# Start aplikasi
go run cmd/main.go

# Test endpoint
curl http://localhost:8080/api/v1/products
curl http://localhost:8080/api/v1/stocks
```