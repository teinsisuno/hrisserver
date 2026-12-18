-- 0112 — Katalog izin untuk katalog referensi.
INSERT INTO permissions (resource, engine, resource_group, label, mode, action_bit, sort_order)
VALUES ('reference', 'core', 'Organisasi', 'Data Referensi', 'full', NULL, 16)
ON CONFLICT (resource) DO UPDATE SET
  engine = EXCLUDED.engine,
  resource_group = EXCLUDED.resource_group,
  label = EXCLUDED.label,
  mode = EXCLUDED.mode,
  action_bit = EXCLUDED.action_bit,
  sort_order = EXCLUDED.sort_order;

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', TRUE, TRUE, TRUE, TRUE
FROM roles r WHERE r.code = 'hrmanager'
ON CONFLICT (role_id, resource) DO UPDATE SET
  can_view = TRUE, can_create = TRUE, can_update = TRUE, can_delete = TRUE;

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', TRUE, FALSE, FALSE, FALSE
FROM roles r WHERE r.code = 'management'
ON CONFLICT (role_id, resource) DO UPDATE SET
  can_view = TRUE, can_create = FALSE, can_update = FALSE, can_delete = FALSE;

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, 'reference', TRUE, TRUE, TRUE, TRUE
FROM roles r WHERE r.code = 'superadmin'
ON CONFLICT (role_id, resource) DO UPDATE SET
  can_view = TRUE, can_create = TRUE, can_update = TRUE, can_delete = TRUE;
