-- Seeds for Kelontong API Database
-- Run this after creating the schema

-- Insert categories
INSERT INTO categories (name, description, is_active) VALUES
('Makanan', 'Produk makanan dan cemilan', true),
('Minuman', 'Minuman segar dan kemasan', true),
('Peralatan', 'Peralatan rumah tangga dan kebersihan', true),
('Minyak', 'Minyak goreng dan masak', true);

-- Insert users with name and email fields
INSERT INTO users (username, name, email, password, role, is_active) VALUES
('admin', 'Administrator', 'admin@kelontong.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin', true),
('manager', 'Manager Toko', 'manager@kelontong.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'manager', true),
('cashier', 'Kasir Toko', 'cashier@kelontong.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'cashier', true);

-- Insert products with category_id (no min_stock field)
INSERT INTO products (name, barcode, price, cost, stock, category_id, description) VALUES
('Indomie Goreng', '8999999001234', 3500.00, 3000.00, 100, 1, 'Mie instan rasa ayam goreng'),
('Aqua 600ml', '8999999005678', 2500.00, 2000.00, 50, 2, 'Air mineral kemasan 600ml'),
('Beras Premium 5kg', '8999999009012', 65000.00, 60000.00, 20, 1, 'Beras premium kualitas terbaik'),
('Minyak Goreng 1L', '8999999003456', 18000.00, 16000.00, 30, 4, 'Minyak goreng kemasan 1 liter'),
('Gula Pasir 1kg', '8999999007890', 15000.00, 13000.00, 25, 1, 'Gula pasir putih kemasan 1kg'),
('Teh Botol Sosro', '8999999002345', 4000.00, 3500.00, 40, 2, 'Teh botol rasa original'),
('Sabun Mandi Lifebuoy', '8999999006789', 8500.00, 7500.00, 35, 3, 'Sabun mandi antiseptik'),
('Pasta Gigi Pepsodent', '8999999004567', 12000.00, 10500.00, 20, 3, 'Pasta gigi untuk keluarga'),
('Susu UHT Indomilk', '8999999008901', 6500.00, 5800.00, 60, 2, 'Susu UHT plain 250ml'),
('Kopi Kapal Api', '8999999001111', 2000.00, 1700.00, 80, 1, 'Kopi bubuk sachet');

-- Insert sample purchase transactions
INSERT INTO transactions (type, total_amount, date) VALUES
('purchase', 500000.00, '2024-01-01 08:00:00'),
('purchase', 300000.00, '2024-01-02 09:00:00');

-- Insert sample purchase transaction details
INSERT INTO transaction_details (transaction_id, product_id, quantity, unit_price, unit_cost, subtotal) VALUES
-- Purchase 1
(1, 1, 50, 3000.00, 3000.00, 150000.00),
(1, 2, 30, 2000.00, 2000.00, 60000.00),
(1, 3, 5, 60000.00, 60000.00, 300000.00),
-- Purchase 2
(2, 4, 10, 16000.00, 16000.00, 160000.00),
(2, 5, 8, 13000.00, 13000.00, 104000.00),
(2, 6, 20, 3500.00, 3500.00, 70000.00);

-- Insert sample sale transactions
INSERT INTO transactions (type, total_amount, date) VALUES
('sale', 21000.00, '2024-01-03 10:30:00'),
('sale', 45500.00, '2024-01-03 14:15:00'),
('sale', 32000.00, '2024-01-04 11:20:00');

-- Insert sample sale transaction details
INSERT INTO transaction_details (transaction_id, product_id, quantity, unit_price, unit_cost, subtotal) VALUES
-- Sale 1
(3, 1, 3, 3500.00, 3000.00, 10500.00),
(3, 2, 2, 2500.00, 2000.00, 5000.00),
(3, 6, 1, 4000.00, 3500.00, 4000.00),
(3, 9, 1, 6500.00, 5800.00, 6500.00),
-- Sale 2
(4, 3, 1, 65000.00, 60000.00, 65000.00),
(4, 4, 1, 18000.00, 16000.00, 18000.00),
(4, 7, 2, 8500.00, 7500.00, 17000.00),
-- Sale 3
(5, 5, 2, 15000.00, 13000.00, 30000.00),
(5, 8, 1, 12000.00, 10500.00, 12000.00),
(5, 10, 5, 2000.00, 1700.00, 10000.00);

-- Insert sample stock histories
INSERT INTO stock_histories (product_id, movement_type, quantity, stock_before, stock_after, reference, notes) VALUES
(1, 'in', 50, 50, 100, 'purchase', 'Initial stock from purchase'),
(2, 'in', 30, 20, 50, 'purchase', 'Stock replenishment'),
(1, 'out', 3, 100, 97, 'sale', 'Sold to customer'),
(2, 'out', 2, 50, 48, 'sale', 'Sold to customer');

-- Insert sample payments
INSERT INTO payments (transaction_id, amount, method, notes) VALUES
(3, 21000.00, 'cash', 'Cash payment'),
(4, 45500.00, 'transfer', 'Bank transfer'),
(5, 32000.00, 'cash', 'Cash payment');

-- Note: Password for all users is 'password' (hashed with bcrypt)
-- You can login with:
-- admin/password, manager/password, cashier/password