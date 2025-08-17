# API Examples dengan Authentication

## Authentication

### 1. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password123"
  }'
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@kelontong.com",
    "role": "admin",
    "is_active": true
  }
}
```

### 2. Get Profile
```bash
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## User Management (Admin Only)

### 1. Create User
```bash
curl -X POST http://localhost:8080/api/v1/users/ \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "cashier3",
    "email": "cashier3@kelontong.com",
    "password": "password123",
    "role": "cashier"
  }'
```

### 2. Get All Users
```bash
curl -X GET http://localhost:8080/api/v1/users/ \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 3. Update User
```bash
curl -X PUT http://localhost:8080/api/v1/users/2 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "manager",
    "is_active": false
  }'
```

## Protected Endpoints

### 1. Create Product (Manager+)
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Teh Pucuk",
    "barcode": "8999999012345",
    "price": 4000,
    "cost": 3500,
    "stock": 50,
    "min_stock": 10,
    "category": "Minuman"
  }'
```

### 2. Create Transaction (Cashier+)
```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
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

### 3. Get Reports (Manager+)
```bash
# Profit Loss Report
curl -X GET "http://localhost:8080/api/v1/reports/profit-loss?start_date=2024-01-01&end_date=2024-01-31" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# Balance Sheet
curl -X GET http://localhost:8080/api/v1/reports/balance-sheet \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Permission Levels

- **Cashier**: Dapat melihat produk, membuat transaksi, cek stok
- **Manager**: Semua akses Cashier + tambah produk, lihat laporan
- **Admin**: Semua akses Manager + kelola user

## Default Users

| Username | Password | Role | Email |
|----------|----------|------|-------|
| admin | password123 | admin | admin@kelontong.com |
| manager1 | password123 | manager | manager@kelontong.com |
| cashier1 | password123 | cashier | cashier1@kelontong.com |
| cashier2 | password123 | cashier | cashier2@kelontong.com |