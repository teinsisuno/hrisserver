-- 0070 — Email akun terhapus tidak boleh menahan indeks unik.
ALTER TABLE users
  ADD COLUMN deleted_from_email VARCHAR(255) NULL;

UPDATE users
SET deleted_from_email = email,
    email = CONCAT('dihapus+', id, '+', LEFT(email, 180))
WHERE deleted_at IS NOT NULL
  AND deleted_from_email IS NULL;
