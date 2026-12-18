-- 0020 — Seed role dan matriks izin awal.
--
-- Hanya superadmin yang diberi izin penuh. Role lain dibuat kosong; matriksnya
-- diisi pada fase F1 (RBAC & migrasi). Pemetaan user mengikuti role legacy.

INSERT INTO roles (code, name, engine_access, is_system) VALUES
  ('superadmin', 'Super Admin', '["core", "supervisor"]'::jsonb, TRUE),
  ('management', 'Management',  '["core"]'::jsonb, FALSE),
  ('hrmanager',  'HR Manager',  '["core"]'::jsonb, FALSE),
  ('auditor',    'Auditor',     '["supervisor"]'::jsonb, FALSE)
ON CONFLICT (code) DO UPDATE SET
  name = EXCLUDED.name, engine_access = EXCLUDED.engine_access, is_system = EXCLUDED.is_system;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'superadmin'
WHERE u.email = 'superadmin@uranop.com'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'management'
WHERE u.email = 'management@uranop.com'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.code = 'hrmanager'
WHERE u.email = 'hr@uranop.com'
ON CONFLICT DO NOTHING;

-- Superadmin: V/C/U/D penuh untuk seluruh resource (core + supervisor).
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, res.resource, TRUE, TRUE, TRUE, TRUE
FROM roles r
JOIN (
  -- Core: data
            SELECT 'branch.profile' AS resource
  UNION ALL SELECT 'work_base'
  UNION ALL SELECT 'work_base.point'
  UNION ALL SELECT 'department'
  UNION ALL SELECT 'position'
  UNION ALL SELECT 'salary_grade'
  UNION ALL SELECT 'employee'
  UNION ALL SELECT 'employee.movement'
  UNION ALL SELECT 'employee.termination'
  UNION ALL SELECT 'employee.contract'
  UNION ALL SELECT 'employee.document'
  UNION ALL SELECT 'employee.family'
  UNION ALL SELECT 'employee.salary'
  UNION ALL SELECT 'employee.compensation'
  UNION ALL SELECT 'employee.grouping'
  UNION ALL SELECT 'employee.reserve'
  UNION ALL SELECT 'schedule.pattern'
  UNION ALL SELECT 'schedule.shift'
  UNION ALL SELECT 'schedule.calendar'
  UNION ALL SELECT 'schedule.roster'
  UNION ALL SELECT 'attendance'
  UNION ALL SELECT 'attendance.log'
  UNION ALL SELECT 'attendance.overtime'
  UNION ALL SELECT 'attendance.consecutive'
  UNION ALL SELECT 'attendance.config'
  UNION ALL SELECT 'attendance.detect'
  UNION ALL SELECT 'leave.type'
  UNION ALL SELECT 'leave.policy'
  UNION ALL SELECT 'leave.period'
  UNION ALL SELECT 'leave.request'
  UNION ALL SELECT 'leave.balance'
  UNION ALL SELECT 'leave.document'
  UNION ALL SELECT 'leave.setting'
  UNION ALL SELECT 'payroll.period'
  UNION ALL SELECT 'payroll.run'
  UNION ALL SELECT 'payroll.entry'
  UNION ALL SELECT 'payroll.thr'
  UNION ALL SELECT 'payroll.config'
  UNION ALL SELECT 'bpjs.membership'
  UNION ALL SELECT 'bpjs.contribution'
  UNION ALL SELECT 'bpjs.config'
  UNION ALL SELECT 'pph.roster'
  UNION ALL SELECT 'pph.annual'
  UNION ALL SELECT 'pph.config'
  UNION ALL SELECT 'nonemployee'
  UNION ALL SELECT 'nonemployee.pph'
  UNION ALL SELECT 'kasbon'
  UNION ALL SELECT 'report'
  UNION ALL SELECT 'report.payroll'
  UNION ALL SELECT 'report.config'
  UNION ALL SELECT 'user'
  UNION ALL SELECT 'role'
  UNION ALL SELECT 'permission'
  UNION ALL SELECT 'audit.log'
  UNION ALL SELECT 'notification'
  UNION ALL SELECT 'filemanager'
  UNION ALL SELECT 'instance'
  UNION ALL SELECT 'push'
  UNION ALL SELECT 'page.setting'
  UNION ALL SELECT 'engine.switch'
  UNION ALL SELECT 'dashboard'
  UNION ALL SELECT 'statistic'
  -- Core: aksi (satu bit bermakna, sisanya diabaikan)
  UNION ALL SELECT 'employee.import'
  UNION ALL SELECT 'employee.contract.import'
  UNION ALL SELECT 'employee.salary.import'
  UNION ALL SELECT 'attendance.log.import'
  UNION ALL SELECT 'leave.request.import'
  UNION ALL SELECT 'schedule.roster.import'
  UNION ALL SELECT 'payroll.run.generate'
  UNION ALL SELECT 'schedule.roster.generate'
  UNION ALL SELECT 'leave.accrual'
  UNION ALL SELECT 'pph.roster.generate'
  UNION ALL SELECT 'payroll.thr.generate'
  UNION ALL SELECT 'attendance.overtime.calculate'
  UNION ALL SELECT 'attendance.sync'
  UNION ALL SELECT 'leave.request.approve'
  UNION ALL SELECT 'employee.termination.approve'
  UNION ALL SELECT 'payroll.run.lock'
  UNION ALL SELECT 'payroll.run.unlock'
  UNION ALL SELECT 'payroll.run.close'
  UNION ALL SELECT 'attendance.lock'
  UNION ALL SELECT 'employee.export'
  UNION ALL SELECT 'attendance.export'
  UNION ALL SELECT 'leave.export'
  UNION ALL SELECT 'payroll.export'
  UNION ALL SELECT 'bpjs.export'
  UNION ALL SELECT 'pph.export'
  UNION ALL SELECT 'report.export'
  UNION ALL SELECT 'nonemployee.export'
  UNION ALL SELECT 'employee.contract.print'
  UNION ALL SELECT 'payroll.slip'
  -- Supervisor
  UNION ALL SELECT 'sup.dashboard'
  UNION ALL SELECT 'sup.dataset'
  UNION ALL SELECT 'sup.calculate'
  UNION ALL SELECT 'sup.lock'
  UNION ALL SELECT 'sup.employee'
  UNION ALL SELECT 'sup.attendance'
  UNION ALL SELECT 'sup.payroll'
  UNION ALL SELECT 'sup.pph'
  UNION ALL SELECT 'sup.reconcile'
  UNION ALL SELECT 'sup.finding'
  UNION ALL SELECT 'sup.report'
  UNION ALL SELECT 'sup.setting'
) AS res ON TRUE
WHERE r.code = 'superadmin'
ON CONFLICT (role_id, resource) DO UPDATE SET can_view = TRUE, can_create = TRUE, can_update = TRUE, can_delete = TRUE;
