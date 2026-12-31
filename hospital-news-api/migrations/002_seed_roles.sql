-- 002_seed_roles.sql
-- Seed default RBAC roles

INSERT INTO roles (name, description)
VALUES
    ('super_admin', 'Memiliki akses penuh ke seluruh sistem'),
    ('admin', 'Mengelola berita, kategori, dan publikasi'),
    ('editor', 'Membuat dan mengedit konten berita sesuai permission')
ON CONFLICT (name) DO NOTHING;
