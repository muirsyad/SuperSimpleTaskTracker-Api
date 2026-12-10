-- Seed data: superadmin role and a superadmin user.
-- Safe to run more than once: rows are only inserted when they don't exist yet.
-- Dev only: change the password after first login.

INSERT INTO role (name)
SELECT 'superadmin'
WHERE NOT EXISTS (SELECT 1 FROM role WHERE name = 'superadmin');

INSERT INTO users (name, email, password, role)
SELECT 'Super Admin', 'admin@example.com', '$2a$10$EZM3fzLN107gdCsNto2Xl.Y8q.O/pfFkLDiOaBrTJqpOrrY8MOyTy', r.id
FROM role r
WHERE r.name = 'superadmin'
  AND NOT EXISTS (SELECT 1 FROM users WHERE email = 'admin@example.com');
