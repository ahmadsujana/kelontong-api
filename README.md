# Kelontong API

> 🤖 **Developed with 100% AI**: This project was built using AI assistance for rapid development and best practices implementation.

API backend untuk sistem pencatatan dan kasir kelontong dengan arsitektur clean (layered) menggunakan Golang.

## Fitur

- ✅ Pencatatan transaksi (pembelian & penjualan) dengan auto payment
- ✅ Scan barcode produk dengan search suggestions
- ✅ Laporan laba rugi dengan filter tanggal
- ✅ Dashboard analytics dengan profit margin tracking
- ✅ Manajemen stok dengan purchase tracking
- ✅ Manajemen user dengan role-based access
- ✅ Manajemen kategori produk
- ✅ Tracking unit cost untuk margin calculation
- ✅ Auto cash payment untuk transaksi penjualan
- ✅ Dokumentasi Swagger/OpenAPI

## Teknologi

- **Framework**: Gin
- **ORM**: GORM
- **Database**: MySQL (with PostgreSQL support)
- **Documentation**: Swagger (swaggo/swag)
- **Architecture**: Clean Architecture (Layered)
- **Authentication**: JWT
- **Password**: Bcrypt hashing

## Struktur Project

```
api-kelontong/
├── cmd/
│   └── main.go                 # Entry point aplikasi
├── internal/
│   ├── domain/
│   │   ├── entities/           # Domain entities
│   │   └── repositories/       # Repository interfaces
│   ├── usecases/              # Business logic
│   ├── infrastructure/
│   │   ├── database/          # Database connection
│   │   └── repositories/      # Repository implementations
│   └── delivery/
│       └── http/
│           ├── handlers/      # HTTP handlers
│           └── routes/        # Route definitions
├── docs/                      # Generated Swagger docs
├── .env                       # Environment variables
├── go.mod                     # Go modules
├── Makefile                   # Build commands
└── README.md
```

## Setup

### 1. Install Dependencies

```bash
go mod tidy
```

### 2. Setup Database

```bash
# Install MySQL dan buat database
mysql -u root -p -e "CREATE DATABASE kelontong_db;"

# Atau gunakan Docker
docker run --name mysql-kelontong -e MYSQL_DATABASE=kelontong_db -e MYSQL_USER=kelontong -e MYSQL_PASSWORD=password -e MYSQL_ROOT_PASSWORD=rootpassword -p 3306:3306 -d mysql:8.0

# Import schema dan seed data
mysql -u root -p kelontong_db < database/mysql_schema.sql
mysql -u root -p kelontong_db < database/seeds.sql
```

### 3. Environment Variables

Copy `.env` dan sesuaikan konfigurasi database:

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=kelontong_db

SERVER_PORT=8080
JWT_SECRET=your-jwt-secret-key
```

### 4. Generate Swagger Documentation

```bash
# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Generate docs
swag init -g cmd/main.go -o docs
```

### 5. Run Application

```bash
go run cmd/main.go
```

Atau menggunakan Makefile:

```bash
make swagger  # Generate Swagger docs
make run      # Run application
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - Login user
- `GET /api/v1/auth/profile` - Get user profile

### Products
- `GET /api/v1/products` - List produk dengan pagination & search
- `GET /api/v1/products/{barcode}` - Ambil produk berdasarkan barcode
- `POST /api/v1/products` - Tambah produk (Manager+)
- `PUT /api/v1/products/{id}` - Update produk (Manager+)
- `DELETE /api/v1/products/{id}` - Hapus produk (Manager+)

### Categories
- `GET /api/v1/categories` - List kategori
- `GET /api/v1/categories/names` - List nama kategori

### Transactions
- `GET /api/v1/transactions` - List transaksi dengan pagination
- `POST /api/v1/transactions` - Buat transaksi (auto create payment untuk sale)

### Users (Admin Only)
- `GET /api/v1/users` - List users dengan pagination
- `POST /api/v1/users` - Tambah user
- `PUT /api/v1/users/{id}` - Update user
- `DELETE /api/v1/users/{id}` - Hapus user

## Dokumentasi API

Setelah aplikasi berjalan, akses dokumentasi Swagger di:
```
http://localhost:8080/swagger/index.html
```

## Contoh Request/Response

### 1. Tambah Produk

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Indomie Goreng",
    "barcode": "8999999001234",
    "price": 3500,
    "cost": 3000,
    "stock": 100,
    "category": "Makanan",
    "description": "Mie instan rasa ayam"
  }'
```

**Response:**
```json
{
  "id": 1,
  "name": "Indomie Goreng",
  "barcode": "8999999001234",
  "price": 3500,
  "cost": 3000,
  "stock": 100,
  "category": "Makanan",
  "description": "Mie instan rasa ayam",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
}
```

### 2. Scan Barcode

**Request:**
```bash
curl http://localhost:8080/api/v1/products/8999999001234
```

**Response:**
```json
{
  "id": 1,
  "name": "Indomie Goreng",
  "barcode": "8999999001234",
  "price": 3500,
  "cost": 3000,
  "stock": 100,
  "category": "Makanan",
  "description": "Mie instan rasa ayam"
}
```

### 3. Login

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }'
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "admin",
      "name": "Administrator",
      "role": "admin"
    }
  }
}
```

### 4. Buat Transaksi Penjualan (Auto Payment)

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "type": "sale",
    "details": [
      {
        "product_id": 1,
        "quantity": 2
      }
    ]
  }'
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "type": "sale",
    "total_amount": 7000,
    "date": "2024-01-01T10:00:00Z",
    "details": [
      {
        "id": 1,
        "product_id": 1,
        "quantity": 2,
        "unit_price": 3500,
        "unit_cost": 3000,
        "subtotal": 7000,
        "product": {
          "id": 1,
          "name": "Indomie Goreng",
          "barcode": "8999999001234",
          "price": 3500,
          "cost": 3000
        }
      }
    ]
  }
}
```

### 5. Laporan Laba Rugi

**Request:**
```bash
curl "http://localhost:8080/api/v1/reports/profit-loss?start_date=2024-01-01&end_date=2024-01-31"
```

**Response:**
```json
{
  "period": "2024-01-01 to 2024-01-31",
  "revenue": 7000,
  "cogs": 6000,
  "gross_profit": 1000,
  "net_profit": 1000,
  "generated_at": "2024-01-01T10:00:00Z"
}
```

### 6. Laporan Neraca

**Request:**
```bash
curl http://localhost:8080/api/v1/reports/balance-sheet
```

**Response:**
```json
{
  "period": "2024-01-01",
  "assets": {
    "cash": 0,
    "inventory": 294000,
    "total": 294000
  },
  "liabilities": 0,
  "equity": 294000,
  "generated_at": "2024-01-01T10:00:00Z"
}
```

### 7. Cek Stok

**Request:**
```bash
curl http://localhost:8080/api/v1/stocks
```

**Response:**
```json
[
  {
    "product_id": 1,
    "product_name": "Indomie Goreng",
    "barcode": "8999999001234",
    "stock": 98,
    "status": "OK"
  }
]
```

## Development

### Hot Reload

Install air untuk hot reload:

```bash
go install github.com/cosmtrek/air@latest
make dev
```

### Testing

```bash
make test
```

### Format Code

```bash
make fmt
```

## Clean Architecture

Aplikasi ini menggunakan clean architecture dengan layer:

1. **Domain Layer** (`internal/domain/`): Entities dan repository interfaces
2. **Use Case Layer** (`internal/usecases/`): Business logic
3. **Infrastructure Layer** (`internal/infrastructure/`): Database dan repository implementations
4. **Delivery Layer** (`internal/delivery/`): HTTP handlers dan routes

Dependency mengalir dari luar ke dalam, memastikan business logic tidak bergantung pada framework atau database tertentu.

## Default Users

- **admin/password** - Full access
- **manager/password** - Management access  
- **cashier/password** - Cashier access

## Database Schema

Database menggunakan MySQL dengan tabel:
- `users` - User management dengan role
- `categories` - Kategori produk
- `products` - Master produk dengan barcode unique
- `transactions` - Header transaksi
- `transaction_details` - Detail transaksi dengan unit_cost tracking
- `payments` - Payment records (auto-created untuk sale)
- `stock_histories` - Riwayat perubahan stok

## Key Features

- **Auto Payment**: Sale transactions otomatis create cash payment
- **Unit Cost Tracking**: Setiap transaction detail menyimpan unit cost untuk margin calculation
- **Barcode Unique**: Validasi barcode unique di level database
- **Role-based Access**: Admin, Manager, Cashier dengan permission berbeda
- **Responsive Design**: Frontend responsive untuk mobile dan desktop
- **Real-time Search**: Product search dengan suggestions
- **Profit Tracking**: Complete profit margin analysis