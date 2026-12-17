-- 0070 — Email akun terhapus tidak boleh menahan indeks unik.
--
-- `users.email` unik. Karena penghapusan pengguna bersifat soft delete, baris
-- yang sudah dihapus tetap memegang emailnya, sehingga email itu tidak bisa
-- dipakai lagi — dan INSERT gagal dengan error database, bukan pesan yang jelas.
--
-- Solusi: saat dihapus, email asli dipindahkan ke `deleted_from_email` dan
-- kolom `email` diubah menjadi penanda unik `dihapus+<id>+<email>`. Dengan begitu
-- email asli bebas dipakai akun baru, sementara jejaknya tidak hilang.

ALTER TABLE users
  ADD COLUMN deleted_from_email VARCHAR(255) NULL AFTER email;

UPDATE users
SET deleted_from_email = email,
    email = CONCAT('dihapus+', id, '+', LEFT(email, 180))
WHERE deleted_at IS NOT NULL
  AND deleted_from_email IS NULL;
