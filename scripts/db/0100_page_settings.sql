-- 0100 — Pengaturan tampilan per halaman.
--
-- Satu instalasi = satu cabang, jadi pengaturan halaman berlaku untuk seluruh
-- cabang: satu baris per `page_key`. Nilai default TIDAK disimpan di sini —
-- default hidup di kode halaman; tabel ini hanya menyimpan penyimpangan
-- (kolom tersembunyi, ukuran halaman, urutan) yang dibuat admin.
--
-- `page_key` memakai nama route (mis. `core.platform.pengguna`) supaya tidak
-- ada dua halaman berbagi kunci.
--
-- Tidak ada `branch_id`/`tenant_id`: identitas cabang sudah tunggal di tabel
-- `branch`. Tidak ada `effective_from`/`version`: preferensi tampilan tidak
-- memengaruhi angka payroll, jadi tidak perlu dapat direproduksi per tanggal.

CREATE TABLE IF NOT EXISTS page_settings (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  page_key   VARCHAR(150)    NOT NULL,
  settings   JSON            NOT NULL,
  updated_by BIGINT UNSIGNED NULL,
  created_at TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY page_settings_page_key_unique (page_key),
  CONSTRAINT page_settings_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
