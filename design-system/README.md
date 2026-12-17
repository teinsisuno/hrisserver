# HRIS Design System — Sample v2

Sample statis untuk direview **sebelum** masuk ke aplikasi baru. Tanpa build step,
tanpa server: klik dua kali `index.html` (atau buka lewat browser) — semua CSS/JS/font
dimuat dari folder ini, jadi tetap tampil walau tanpa internet.

## Cara review

1. Buka `index.html` di browser, set lebar jendela ke **1366 × 768** (target layar HR).
2. Klik tombol **Light / Dark** di kanan atas — setiap komponen harus terbaca di dua mode.
3. Coba interaksi di tiap bagian: dropdown, combobox (ketik untuk cari, ↑↓, Enter),
   multi-select (pilih 4 → chip diringkas “+N”), drawer, tabel (klik baris, sort,
   pilih semua).
4. Screenshot acuan ada di `shots/` — boleh dibuka langsung tanpa browser.

## Isi

```
design-system/
├── index.html          ← halaman kitchen sink (semua komponen)
├── css/
│   ├── tokens.css      ← warna, ukuran, radius, bayangan, layout shell
│   ├── components.css  ← seluruh komponen (tombol, field, popover, tabel, drawer…)
│   └── demo.css        ← kerangka halaman demo saja (tidak ikut aplikasi)
├── js/app.js           ← perilaku komponen (vanilla JS, tanpa library)
├── fonts/              ← Roboto Condensed + Boxicons (lokal, bukan CDN)
├── vendor/             ← CSS Boxicons
└── shots/              ← tangkapan layar 1366×768, light & dark
```

## Yang dipertahankan (agar pengguna tidak merasa asing)

- Warna merek teal `#0f766e` (light) / `#2dd4bf` (dark), font **Roboto Condensed**, ikon Boxicons.
- Kepadatan: kontrol **36px**, sel tabel `8/12px`, radius **6px**.
- Shell: sidebar **220px** (ciut **72px**), topbar **48px**, footer **33px**, padding halaman **16px**
  (**12px** di ≤1440px).
- Target layar 1366 × 768, light + dark.

## Yang diperbaiki

| Masalah sekarang | Perbaikan di sample |
|---|---|
| 301 `<select>` mentah + 110 `SelectInput` + 15 `SearchableSelect` → tampilan beda-beda | Satu keluarga kontrol: **Dropdown** (aksi), **Combobox** (pilih satu + cari), **Multi-select** (pilih banyak + chip) |
| Tombol 375 mentah vs 723 `BaseButton` | 6 varian × 3 ukuran, satu resep; `ui-btn-icon`, `ui-row-action` |
| Tabel terpotong, header hilang, kolom sempit | `colgroup` lebar eksplisit, **header sticky**, angka rata kanan + tabular, bulk bar, pagination menempel di kartu |
| Form berantakan (jarak & error tidak konsisten) | Grid **12 kolom**, satu pola field: label 12px + kontrol 36px + hint/error 11px, jarak 6/16px |
| Terlalu banyak pindah halaman | **Drawer** untuk detail/edit; tabel tetap terlihat di belakang |
| Generate selalu global | Pola **scope picker**: per group / per karyawan / pilih beberapa / semua |
| Dark mode pecah | Token dua lapis (`surface`/`ink`/`line`) + `color-scheme` |
| Ikon bergantung CDN | Font ikon & font teks **lokal** |

## Pemetaan token lama → baru

| Lama | Baru |
|---|---|
| `--bg-main` | `--surface-page` |
| `--bg-card` | `--surface-card` |
| `--bg-elevated` | `--surface-sunken` / `--surface-panel` |
| `--bg-hover` | `--surface-hover` |
| `--text-main` | `--ink-strong` |
| `--text-muted` | `--ink-muted` |
| `--primary` | `--brand` |
| `--primary-soft` | `--brand-soft` |
| `--border-soft` | `--line` |
| `--bg-scrim` | `--overlay` |
| `--radius-control` | `--r-sm` |

## Catatan teknis

- **Tanpa Tailwind** di komponen baru: seluruh gaya ada di CSS bertoken. Tailwind tetap
  boleh dipakai di level halaman bila perlu, tapi komponen tidak bergantung utility class.
- Perilaku memakai atribut `data-*` (`data-pop`, `data-combo`, `data-multi`, `data-open`,
  `data-tabs`, `data-table`) sehingga markup contoh bisa dipindahkan ke Vue apa adanya.
- Belum termasuk: pagination server-side nyata, validasi form, focus-trap penuh di drawer,
  dan audit kontras WCAG. Itu masuk saat porting ke komponen Vue (fase berikutnya).

## Yang perlu diputuskan

1. Warna & kontras — sudah pas, atau ada yang terlalu pudar?
2. Kerapatan 36px — cukup lega di 1366×768, atau perlu 32px untuk tabel padat?
3. Lebar drawer 460px (dan 620px untuk form panjang) — cocok?
4. Ada komponen di aplikasi sekarang yang belum tercakup di sample?
