-- 0112 — Katalog izin untuk katalog referensi.
--
-- Resource `reference` belum ada di katalog 0050. Superadmin memakai wildcard,
-- tetapi baris matriksnya tetap diisi agar layar Role & Izin menampilkan centang
-- yang sebenarnya.

INSERT INTO permissions (resource, engine, resource_group, label, mode, action_bit, sort_order)
VALUES ('reference', 'core', 'Organisasi', 'Data Referensi', 'full', NULL, 16)
ON DUPLICATE KEY UPDATE
  engine = VALUES(engine),
  resource_group = VALUES(resource_group),
  label = VALUES(label),
  mode = VALUES(mode),
  action_bit = VALUES(action_bit),
  sort_order = VALUES(sort_order);

-- HR Manager: mengelola katalog referensi.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', 1, 1, 1, 1
FROM roles r
WHERE r.code = 'hrmanager'
ON DUPLICATE KEY UPDATE
  can_view = 1, can_create = 1, can_update = 1, can_delete = 1;

-- Management: hanya membaca.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', 1, 0, 0, 0
FROM roles r
WHERE r.code = 'management'
ON DUPLICATE KEY UPDATE
  can_view = 1, can_create = 0, can_update = 0, can_delete = 0;

-- Superadmin: baris eksplisit untuk tampilan matriks (wildcard tetap berlaku).
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', 1, 1, 1, 1
FROM roles r
WHERE r.code = 'superadmin'
ON DUPLICATE KEY UPDATE
  can_view = 1, can_create = 1, can_update = 1, can_delete = 1;
