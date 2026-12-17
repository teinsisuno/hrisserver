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
  ('monitoring', 'Monitoring Admin',  JSON_ARRAY('core'),       0, 0),
  ('pengawas',   'Pengawas',          JSON_ARRAY('supervisor'), 0, 0),
  ('kasbon',     'Petugas Kasbon',    JSON_ARRAY('core'),       0, 0)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  engine_access = VALUES(engine_access),
  is_system = VALUES(is_system),
  all_permissions = VALUES(all_permissions);

DELETE rp FROM role_permissions rp
  JOIN roles r ON r.id = rp.role_id
WHERE r.code IN ('monitoring', 'pengawas', 'kasbon');

-- monitoring: hanya melihat dashboard admin.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'dashboard', 1, 0, 0, 0 FROM roles r WHERE r.code = 'monitoring';

-- pengawas: hanya melihat dashboard audit.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'sup.dashboard', 1, 0, 0, 0 FROM roles r WHERE r.code = 'pengawas';

-- kasbon: mengelola kasbon penuh + halaman pendarat.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'kasbon', 1, 1, 1, 1 FROM roles r WHERE r.code = 'kasbon';

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'dashboard', 1, 0, 0, 0 FROM roles r WHERE r.code = 'kasbon';

-- Penetapan role: tepat satu role per akun (role lama dilepas lebih dulu).
DELETE ur FROM user_roles ur
  JOIN users u ON u.id = ur.user_id
WHERE u.email IN (
  'hr@uranop.com', 'hrast@uranop.com',
  'hrbranch@uranop.com', 'hrbast@uranop.com',
  'adm@uranop.com'
);

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'monitoring'
WHERE u.email IN ('hr@uranop.com', 'hrast@uranop.com');

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'pengawas'
WHERE u.email IN ('hrbranch@uranop.com', 'hrbast@uranop.com');

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'kasbon'
WHERE u.email = 'adm@uranop.com';
