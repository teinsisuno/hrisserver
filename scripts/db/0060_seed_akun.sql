-- 0060 — Role akses terbatas untuk empat akun lama, plus penetapannya.
--
-- Permintaan pemilik produk (29 Nov 2026):
--   hr@ + hrast@     → hanya dashboard engine admin (core)
--   hrbranch@ + hrbast@ → hanya dashboard engine supervisor
--   adm@             → hanya kasbon
--
-- Role `hrmanager` TIDAK dipersempit: matriksnya tetap 84 izin supaya siap dipakai
-- akun staf HR yang sesungguhnya. Akun lama dipindah ke role sempit di bawah, dan
-- semuanya masih bisa diubah kapan saja lewat layar matriks izin (User Manager).
--
-- Catatan: role `kasbon` ikut diberi V pada `dashboard` karena dashboard adalah
-- halaman pendarat setelah login. Tanpa itu akun tersebut mendarat di 403.
-- KPI sensitif di dashboard (total payroll) perlu dibatasi per izin pada fase
-- modul payroll; dicatat sebagai tindak lanjut, bukan diabaikan.

INSERT INTO roles (code, name, engine_access, is_system, all_permissions) VALUES
  ('monitoring', 'Monitoring Admin',  '["core"]'::jsonb,       FALSE, FALSE),
  ('pengawas',   'Pengawas',          '["supervisor"]'::jsonb, FALSE, FALSE),
  ('kasbon',     'Petugas Kasbon',    '["core"]'::jsonb,       FALSE, FALSE)
ON CONFLICT (code) DO UPDATE SET
  name = EXCLUDED.name, engine_access = EXCLUDED.engine_access, is_system = EXCLUDED.is_system, all_permissions = EXCLUDED.all_permissions;

DELETE FROM role_permissions rp
  USING roles r
WHERE r.id = rp.role_id AND r.code IN ('monitoring', 'pengawas', 'kasbon');

-- monitoring: hanya melihat dashboard admin.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'dashboard', TRUE, FALSE, FALSE, FALSE FROM roles r WHERE r.code = 'monitoring';

-- pengawas: hanya melihat dashboard audit.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'sup.dashboard', TRUE, FALSE, FALSE, FALSE FROM roles r WHERE r.code = 'pengawas';

-- kasbon: mengelola kasbon penuh + halaman pendarat.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'kasbon', TRUE, TRUE, TRUE, TRUE FROM roles r WHERE r.code = 'kasbon';

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'dashboard', TRUE, FALSE, FALSE, FALSE FROM roles r WHERE r.code = 'kasbon';

-- Penetapan role: tepat satu role per akun (role lama dilepas lebih dulu).
DELETE FROM user_roles ur
  USING users u
WHERE u.id = ur.user_id AND u.email IN (
  'hr@uranop.com', 'hrast@uranop.com',
  'hrbranch@uranop.com', 'hrbast@uranop.com',
  'adm@uranop.com'
);

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'monitoring'
WHERE u.email IN ('hr@uranop.com', 'hrast@uranop.com')
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'pengawas'
WHERE u.email IN ('hrbranch@uranop.com', 'hrbast@uranop.com')
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'kasbon'
WHERE u.email = 'adm@uranop.com'
ON CONFLICT DO NOTHING;
