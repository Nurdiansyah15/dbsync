-- SELECT QUERY
SELECT id, name, price, stock, created_at 
FROM products 
WHERE stock > 0

-- INSERT QUERY
INSERT INTO products_backup (id, name, price, stock, created_at) 
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE 
  name = VALUES(name),
  price = VALUES(price),
  stock = VALUES(stock),
  created_at = VALUES(created_at)