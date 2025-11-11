-- SELECT QUERY
SELECT id, name, email, created_at 
FROM users 
WHERE created_at > DATE_SUB(NOW(), INTERVAL 1 DAY)

-- INSERT QUERY
INSERT INTO users_backup (id, name, email, created_at) 
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE 
  name = VALUES(name),
  email = VALUES(email),
  created_at = VALUES(created_at)