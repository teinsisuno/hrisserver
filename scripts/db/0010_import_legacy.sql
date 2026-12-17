-- require-database: hris_go
-- 0010 — Impor awal dari aplikasi lama.
--
-- Struktur tabel disalin apa adanya (CREATE TABLE ... LIKE) supaya query
-- dashboard dan laporan tidak perlu diterjemahkan ulang. Data lama TIDAK
-- diubah; hris_go tetap milik aplikasi yang berjalan di port 8090.
--
-- File ini dilewati otomatis bila database hris_go tidak ada.

CREATE TABLE IF NOT EXISTS work_bases              LIKE hris_go.work_bases;
CREATE TABLE IF NOT EXISTS departments             LIKE hris_go.departments;
CREATE TABLE IF NOT EXISTS positions               LIKE hris_go.positions;
CREATE TABLE IF NOT EXISTS employees               LIKE hris_go.employees;
CREATE TABLE IF NOT EXISTS employee_profiles       LIKE hris_go.employee_profiles;
CREATE TABLE IF NOT EXISTS employee_work_histories LIKE hris_go.employee_work_histories;
CREATE TABLE IF NOT EXISTS employee_contracts      LIKE hris_go.employee_contracts;
CREATE TABLE IF NOT EXISTS leave_types             LIKE hris_go.leave_types;
CREATE TABLE IF NOT EXISTS leave_requests          LIKE hris_go.leave_requests;
CREATE TABLE IF NOT EXISTS pay_periods             LIKE hris_go.pay_periods;
CREATE TABLE IF NOT EXISTS pay_records             LIKE hris_go.pay_records;
CREATE TABLE IF NOT EXISTS audit_logs              LIKE hris_go.audit_logs;
CREATE TABLE IF NOT EXISTS konstanta               LIKE hris_go.konstanta;
CREATE TABLE IF NOT EXISTS companies               LIKE hris_go.companies;

INSERT IGNORE INTO users (id, uuid, name, email, email_verified_at, password, remember_token,
    employee_number, phone, is_active, last_login_at, last_login_ip, created_at, updated_at, deleted_at)
SELECT id, uuid, name, email, email_verified_at, password, remember_token,
    employee_number, phone, is_active, last_login_at, last_login_ip, created_at, updated_at, deleted_at
FROM hris_go.users;

INSERT IGNORE INTO work_bases              SELECT * FROM hris_go.work_bases;
INSERT IGNORE INTO departments             SELECT * FROM hris_go.departments;
INSERT IGNORE INTO positions               SELECT * FROM hris_go.positions;
INSERT IGNORE INTO employees               SELECT * FROM hris_go.employees;
INSERT IGNORE INTO employee_profiles       SELECT * FROM hris_go.employee_profiles;
INSERT IGNORE INTO employee_work_histories SELECT * FROM hris_go.employee_work_histories;
INSERT IGNORE INTO employee_contracts      SELECT * FROM hris_go.employee_contracts;
INSERT IGNORE INTO leave_types             SELECT * FROM hris_go.leave_types;
INSERT IGNORE INTO leave_requests          SELECT * FROM hris_go.leave_requests;
INSERT IGNORE INTO pay_periods             SELECT * FROM hris_go.pay_periods;
INSERT IGNORE INTO pay_records             SELECT * FROM hris_go.pay_records;
INSERT IGNORE INTO audit_logs              SELECT * FROM hris_go.audit_logs;
INSERT IGNORE INTO konstanta               SELECT * FROM hris_go.konstanta;
INSERT IGNORE INTO companies               SELECT * FROM hris_go.companies;
