INSERT INTO products (sku, name, price, stock, is_active)
VALUES
('SKU-001', 'Laptop Lenovo ThinkPad E14', 12500000, 25, TRUE),
('SKU-002', 'Laptop ASUS VivoBook 14', 9500000, 18, TRUE),
('SKU-003', 'Wireless Mouse Logitech M185', 175000, 50, TRUE),
('SKU-004', 'Mechanical Keyboard Keychron K2', 1250000, 12, TRUE),
('SKU-005', 'Monitor LG 24 Inch', 1850000, 8, TRUE),
('SKU-006', 'USB Hub 4 Port', 125000, 35, TRUE),
('SKU-007', 'External SSD Samsung 1TB', 1650000, 15, TRUE),
('SKU-008', 'Headset Logitech H390', 450000, 20, TRUE),
('SKU-009', 'Webcam Logitech C920', 1100000, 10, TRUE),
('SKU-010', 'Mouse Pad Gaming XL', 95000, 60, TRUE),
('SKU-011', 'HDMI Cable 2 Meter', 75000, 5, TRUE),
('SKU-012', 'Laptop Stand Aluminium', 250000, 0, TRUE),
('SKU-013', 'USB Flash Drive 64GB', 85000, 30, FALSE),
('SKU-014', 'Wireless Keyboard Logitech K380', 550000, 14, TRUE);

INSERT INTO stock_movements
(product_id, type, qty, note)
SELECT id, 'in', stock, 'Initial stock'
FROM products
WHERE stock > 0;

INSERT INTO sales_orders (customer, status, total)
VALUES
('PT Teknologi Indonesia', 'CREATED', 350000),
('CV Digital Nusantara', 'CREATED', 1250000);

INSERT INTO sales_order_items
(order_id, sku, qty, unit_price)
VALUES
(1, 'SKU-003', 2, 175000),
(2, 'SKU-004', 1, 1250000);
