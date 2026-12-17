# Katalog Komponen UI

Acuan tunggal untuk komponen antarmuka HRIS v2. Melengkapi
[`arsitektur.md`](arsitektur.md) §5.

**Tujuan:** tidak ada halaman yang menulis ulang tombol, modal, tabel, atau format uang.
Satu komponen, satu perilaku, satu tampilan — di kedua engine (`core` dan `supervisor`).

---

## 0. Status saat ini

Yang **sudah ada** di `web/src/` (dari pekerjaan sebelumnya):

| Komponen | Berkas | Kelas CSS | Catatan |
|---|---|---|---|
| `UiButton` | `components/UiButton.vue` | `.ui-btn` + 6 varian, 3 ukuran | siap |
| `UiBadge` | `components/UiBadge.vue` | `.ui-badge` | siap |
| `UiField` | `components/UiField.vue` | `.ui-field`, `.ui-label` | siap (label, hint, error, required) |
| `UiCombobox` | `components/UiCombobox.vue` | `.ui-select-trigger`, `.ui-pop` | siap (cari, ↑↓, Enter) |
| `UiMultiSelect` | `components/UiMultiSelect.vue` | `.ui-multi`, `.ui-chip` | siap (chip diringkas `+N`) |
| `UiPagination` | `components/UiPagination.vue` | `.ui-pagination` | siap |
| `UiDataTable` | `components/UiDataTable.vue` | `.ui-table` | sort, pilih baris, skeleton |
| `UiDrawer` | `components/UiDrawer.vue` | `.ui-drawer` | belum focus-trap penuh |
| `UiToastHost` | `components/UiToastHost.vue` | `.ui-toast-stack` | host + `lib/toast.js` (`toast.success/error/info`); tinggal diseragamkan jadi `useToast()` |

Yang **sudah ada kelas CSS-nya tetapi belum ada komponen Vue-nya** — ini pekerjaan murah,
tinggal membungkus:

`.ui-modal` · `.ui-scrim` · `.ui-dialog-icon` · `.ui-menu` · `.ui-pop` · `.ui-alert` ·
`.ui-empty` · `.ui-skeleton` · `.ui-spinner` · `.ui-tabs` · `.ui-bulkbar` · `.ui-stat` ·
`.ui-chip` · `.ui-avatar` · `.ui-switch` · `.ui-checkbox` · `.ui-radio` · `.ui-form-grid` ·
`.ui-form-section` · `.ui-page-head` · `.ui-toolbar` · `.ui-table-toolbar` · `.ui-page` ·
`.ui-card` (+ head/desc)

Yang **belum ada sama sekali** (CSS + komponen): **tooltip**, **popover generik**,
**date/month picker**, **file upload**, **progress**, **timeline**, **stepper**,
**money input**, **import wizard**, **print frame**.

---

## 1. Prinsip

1. **Tidak ada gaya di dalam halaman.** Halaman menyusun komponen; gaya datang dari
   `styles/components.css` dan token. Tidak ada `style="…"` kecuali nilai dinamis (lebar kolom,
   posisi tooltip).
2. **Komponen tidak memanggil API.** Tidak ada `fetch` di dalam komponen UI. Data masuk lewat
   props, aksi keluar lewat emits.
3. **Komponen tidak tahu domain.** `UiDataTable` tidak tahu apa itu karyawan. Yang tahu domain
   adalah komponen di `components/domain/` (mis. `UiEmployeePicker`).
4. **Izin bukan urusan tampilan, tapi tampilan harus patuh.** Tombol aksi memakai
   `UiActionButton` / directive `v-can`, bukan `v-if="can('...')"` yang ditulis ulang di
   setiap halaman.
5. **Aksesibilitas bukan tambahan.** Setiap overlay menangani ESC, focus trap, dan
   mengembalikan fokus. Setiap tombol ikon punya label (terlihat atau `aria-label`).
6. **Satu bahasa di kode, satu bahasa di layar.** Props/emits Bahasa Inggris; teks yang tampil
   Bahasa Indonesia dan selalu bisa ditimpa lewat props.
7. **Didaftarkan global.** Semua komponen di `src/components` dipasang lewat satu installer
   (`components/index.js`), sehingga halaman tidak menulis blok `import` panjang.

---

## 2. Katalog

Kolom **Prioritas**: **P0** = dibutuhkan F0–F3 (fondasi & modul pilot) · **P1** = F4–F5
(modul inti & supervisor) · **P2** = menyusul.

Tanda **✅** berarti komponennya **sudah ada** di `web/src/components/` dan siap dipakai.
Tanpa tanda itu, barisnya masih rencana — jangan dipakai di halaman baru sebelum dibuat.
Keadaan nyata per 29 November 2026: `UiIcon`, `UiTooltip`, `UiButton`, `UiCard`,
`UiBadge`, `UiAvatar`, `UiAlert`, `UiEmptyState`, `UiDataTable`, `UiPageHeader`,
`UiStatCard`, `UiModal`, `UiConfirmDialog`, `UiToastHost`, `EngineToggle`.
Kontrol form memakai kelas CSS design system (`.ui-field`, `.ui-control`, `.ui-switch`,
`.ui-checkbox`) sampai komponen pembungkusnya dibuat.

### A. Fondasi

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| `UiIcon` ✅ | Ikon Boxicons terstandar (ukuran, warna, `aria-hidden`) | `name`, `size`, `spin` | P0 |
| `UiTooltip` ✅ | Label singkat saat hover/focus | `content`, `placement`, `delay`, `disabled` | **P0** |
| `UiPopover` | Panel kecil mengambang (basis menu/tooltip kaya) | `open`, `placement`, `width` | P0 |
| `UiMenu` | Menu aksi (item, separator, danger, disabled+hint) | `items[]`, `placement` | P0 |
| `UiTeleport` | Target overlay tunggal `#ui-overlay-root` (z-index konsisten) | — | P0 |
| `UiSrOnly` | Teks hanya untuk pembaca layar | — | P0 |

### B. Kontrol form (dibungkus `UiField`)

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| `UiField` ✅ | Bungkus label + kontrol + hint/error | `label`, `required`, `hint`, `error` | P0 |
| `UiInput` | Teks/angka/password, prefix & suffix, clearable | `modelValue`, `type`, `prefixIcon`, `clearable`, `maxlength` | P0 |
| `UiTextarea` | Teks panjang, auto-grow, penghitung karakter | `rows`, `autoGrow`, `maxlength` | P0 |
| `UiSelect` ✅ | Pilihan tunggal ringan tanpa pencarian | `options`, `modelValue` | P0 |
| `UiCombobox` | Pilihan tunggal + pencarian | `options`, `modelValue`, `searchable` | P0 |
| `UiMultiSelect` | Pilihan banyak + chip | `options`, `modelValue` | P0 |
| `UiCheckbox` / `UiRadio` / `UiSwitch` | Kontrol pilihan (CSS sudah ada) | `modelValue`, `label`, `indeterminate` | P0 |
| `UiSearchInput` | Pencarian dengan debounce + tombol bersihkan | `modelValue`, `debounce`, `placeholder` | P0 |
| `UiNumberInput` | Angka dengan min/max/step, format ribuan | `min`, `max`, `step`, `decimals` | P1 |
| `UiMoneyInput` | Rupiah: format saat blur, angka mentah saat fokus | `modelValue`, `currency`, `allowNegative` | P1 |
| `UiPercentInput` | Persen 0–100 (tarif BPJS/PPh) | `decimals` | P1 |
| `UiDateInput` | Tanggal dengan kalender, format `dd/mm/yyyy` | `modelValue`, `min`, `max`, `displayFormat` | P1 |
| `UiDateRangePicker` | Rentang tanggal (cuti, laporan) | `modelValue: {from,to}`, `presets` | P1 |
| `UiMonthPicker` | Bulan+tahun (periode absensi/gaji) | `modelValue: {month,year}`, `min`, `max` | P1 |
| `UiTimeInput` | Jam:menit (shift, jam kerja) | `modelValue`, `step` | P1 |
| `UiFileInput` | Unggah berkas: drag & drop, tipe, ukuran, progres | `accept`, `maxSize`, `multiple`, `progress` | P1 |
| `UiPhotoUpload` | Foto karyawan dengan pratinjau & hapus | `modelValue`, `shape`, `maxSize` | P2 |
| `UiSignaturePad` | Tanda tangan (slip, formulir cuti) | `modelValue` (dataURL) | P2 |

### C. Overlay & umpan balik

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| **`UiModal`** ✅ | Dialog terpusat; footer lewat slot, tutup Esc/backdrop, kunci scroll | `open`, `title`, `description`, `size` (`md`/`lg`), `closeable`; event `close` | **P0** |
| **`UiConfirmDialog`** ✅ | Konfirmasi aksi merusak (dipakai hapus pengguna/role) | `open`, `title`, `message`, `danger`, `confirmLabel`, `cancelLabel`, `loading`; event `confirm`/`close` | **P0** |
| `UiDrawer` | Panel samping untuk detail/edit (belum ada; form IAM memakai `UiModal`) | `open`, `size`, `title` | P0 |
| `UiToastHost` ✅ + `useToast()` | Notifikasi ringkas (sukses/gagal/info) | `useToast().success/error/info` | P0 |
| `UiAlert` | Pesan inline yang menetap (info/success/warning/danger) | `variant`, `title`, `dismissible` | P0 |
| `UiEmptyState` | Data kosong: ikon, judul, deskripsi, aksi | `icon`, `title`, `description` | P0 |
| `UiErrorState` | Gagal memuat + tombol "Coba lagi" | `message`, `onRetry` | P0 |
| `UiSkeleton` / `UiSpinner` | Placeholder memuat | `rows`, `variant` | P0 |
| `UiProgressBar` | Kemajuan impor/hitung (`processed/total`) | `value`, `max`, `label` | P1 |
| `UiProgressOverlay` | Menutupi area selama proses panjang + tombol batal | `open`, `title`, `value` | P1 |
| `UiUnsavedGuard` | Peringatan perubahan belum disimpan saat pindah halaman | `dirty`, `when` | P1 |

### D. Data display

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| `UiDataTable` ✅ | Tabel server-side: sort, pilih, sticky header, kolom dari pengaturan halaman, aksi baris, muat/gagal/kosong | `columns`, `rows`, `loading`, `selectable`, `stickyHeader` | P0 |
| `UiPagination` ✅ | Navigasi halaman | sudah ada | P0 |
| `UiToolbar` / `UiTableToolbar` | Baris alat: cari, filter, aksi kanan | slot kiri/kanan | P0 |
| `UiBulkBar` | Bar aksi massal saat baris dipilih | `count`, `actions` | P0 |
| `UiBadge` ✅ · `UiStatusBadge` ✅ | Badge generik vs peta status domain → warna+label | `status`, `map` | P0 |
| `UiChip` | Filter aktif / nilai multi | `label`, `removable` | P0 |
| `UiAvatar` | Foto/inisial karyawan | `src`, `name`, `size` | P0 |
| `UiStatCard` | Kartu KPI dashboard (angka, label, delta, ikon) | `label`, `value`, `delta`, `icon` | P0 |
| `UiKvList` | Daftar label–nilai (detail karyawan, ringkasan) | `items[]`, `columns` | P0 |
| `UiTabs` | Tab halaman (dengan hitungan) | `tabs[]`, `modelValue` | P0 |
| `UiTimeline` | Riwayat: mutasi, ledger cuti, jejak audit | `items[]` | P1 |
| `UiAccordion` | Bagian yang bisa dilipat (pengaturan, bantuan) | `items[]` | P1 |
| `UiTreeView` | Struktur berjenjang (work base → bagian, file manager) | `nodes[]`, `expandable` | P2 |
| `UiKanban` + `UiKanbanColumn` | Papan seret-lepas (grouping karyawan, pola kerja) | `columns`, `items`, `onDrop` | P2 |
| `UiMoneyText` · `UiNumberText` · `UiDateText` · `UiDurationText` | Angka/tanggal/durasi terformat, rata kanan, tabular | `value`, `format` | P0 |

### E. Navigasi & kerangka halaman

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| `UiPageHeader` ✅ | Judul + deskripsi + aksi kanan (+ breadcrumb) | `title`, `subtitle`, `#actions` | P0 |
| `UiCard` ✅ | Wadah konten (head, desc, body, footer) | `title`, `description`, `flush` | P0 |
| `UiFormSection` | Kelompok field berjudul + deskripsi | `title`, `description` | P0 |
| `UiBreadcrumb` | Jejak navigasi | `items[]` | P1 |
| `UiStepper` | Langkah wizard (impor 2 fase, setup) | `steps[]`, `current` | P1 |
| **`EngineToggle`** | Tombol Core ⇄ Supervisor (hanya bila berhak) | — | P0 |
| **`WorkBaseSelect`** | Pemilih work base aktif (scope data) | `modelValue` | P0 |
| `UiPeriodPicker` | Pemilih periode (gabungan `UiMonthPicker` + daftar periode) | `modelValue` | P1 |
| `UiBranchBadge` / `UiEngineBadge` | Penanda cabang & engine aktif | — | P1 |
| `UiPageSettingsPanel` | Panel gerigi: kolom tabel & preferensi halaman | `pageKey`, `defaults` | P1 |
| `UiGlobalSearch` | Pencarian cepat lintas modul (⌘K) | — | P2 |

### F. Domain HRIS (dipakai banyak halaman)

| Komponen | Fungsi | Props utama | Prioritas |
|---|---|---|---|
| `UiActionButton` ✅ | Tombol yang tahu izin: disabled + alasan tooltip otomatis | `resource`, `action`, `label`, `icon` | P0 |
| `UiEmployeePicker` | Cari karyawan (nama/NIK/kode), tunggal/banyak, ter-scope work base | `modelValue`, `multiple`, `workBaseId` | P1 |
| `UiApprovalActions` | Setujui/tolak dengan alasan wajib (cuti, terminasi, perubahan) | `resourceId`, `onApprove`, `onReject` | P1 |
| `UiReasonDialog` | Dialog alasan wajib untuk aksi destruktif | `modelValue`, `title`, `minLength` | P1 |
| `UiImportWizard` | 4 langkah: unggah → petakan kolom → pratinjau → hasil | `template`, `endpoint`, `mapping` | P1 |
| `UiImportPreviewTable` | Pratinjau baris valid/gagal + alasan per baris | `rows`, `errors` | P1 |
| `UiExportMenu` | Unduh xlsx / PDF / cetak, dengan status proses | `endpoint`, `filename` | P1 |
| `UiPrintFrame` | Render HTML cetak di iframe tersembunyi lalu `print()` | `html` | P1 |
| `UiReportShell` | Kerangka laporan: filter, ringkasan, tabel, ekspor | `filters`, `endpoint` | P1 |
| `UiDatasetStatus` | Status dataset audit + aksi tarik/impor/hitung/kunci | `dataset` | P1 |
| `UiReconcileTable` | Tabel selisih Core vs Supervisor (3 kolom nilai + status) | `rows` | P1 |
| `UiFindingForm` | Form catatan temuan auditor | `modelValue` | P1 |
| `UiTerbilang` | Angka → kata ("tiga juta lima ratus ribu") untuk slip gaji | `value` | P1 |
| `UiAuditTrail` | Siapa mengubah apa, kapan (dari `audit_logs`) | `entity`, `id` | P2 |

### G. Pendukung non-visual (composable & directive)

| Nama | Fungsi | Prioritas |
|---|---|---|
| `usePermission()` | `can(resource, bit)`, `canView/Create/Update/Delete/Process` | P0 |
| `v-can` | Directive sembunyikan elemen tanpa izin V (`v-can:create="'employee'"`) | P0 |
| `useToast()` | `success/error/info/warning` — satu antrean toast | P0 |
| `useConfirm()` | Konfirmasi imperatif: `await confirm({...})` / `confirmDanger()` | P0 |
| `useForm()` | State form, `dirty`, validasi, submit, pemetaan error 422 → field | P0 |
| `useTable()` | Page/sort/filter/selection + sinkron ke query URL | P0 |
| `useFocusTrap()` | Jebakan fokus untuk modal/drawer | P0 |
| `useClickOutside()` | Tutup popover saat klik di luar | P0 |
| `useCurrency()` · `useDateFormat()` · `useDuration()` | Format uang, tanggal, durasi (jam lembur → "3j 30m") | P0 |
| `useExport()` · `usePrint()` · `useUpload()` | Unduh berkas, cetak, unggah dengan progres | P1 |
| `useUnsavedChanges()` | Blokir navigasi saat ada perubahan | P1 |
| `useHotkey()` | Pintasan papan tombol (ESC, ⌘K, Enter) | P2 |

---

## 3. Kontrak komponen kunci

### 3.1 `UiModal`

```text
UiModal
├─ props
│   modelValue   boolean            v-model buka/tutup
│   title        string
│   description  string             kalimat bantu di bawah judul
│   size         'sm'|'md'|'lg'|'xl'|'full'   (md default, 520px)
│   persistent   boolean            true = klik backdrop / ESC tidak menutup
│   loading      boolean            true = tombol aksi menunggu, tak bisa ditutup
│   closeOnEsc   boolean (default true)
│   initialFocus string             selector elemen yang difokuskan saat buka
├─ emits
│   update:modelValue · close(reason) · opened · closed
├─ slots
│   default · header · footer · title-actions
└─ perilaku wajib
    role="dialog" aria-modal="true" aria-labelledby
    focus trap; ESC menutup (kecuali persistent); fokus kembali ke pemicu
    body scroll lock; Teleport ke #ui-overlay-root; z-index 50
```

Aturan pakai:

- **Modal** untuk keputusan/konfirmasi/formulir pendek (≤ 8 field).
- **Drawer** untuk detail/edit panjang (form karyawan, pengaturan) agar tabel di belakang tetap terlihat.
- **Halaman penuh** untuk formulir multi-bagian (tambah karyawan) — bukan modal.
- Footer baku: `[Batal] [Aksi utama]`; aksi utama memakai `UiActionButton` bila terikat izin.

### 3.2 `UiTooltip`

```text
UiTooltip
├─ props
│   content     string             teks singkat (≤ 80 karakter, satu baris)
│   placement   'top'|'bottom'|'left'|'right'   (auto-flip bila sempit)
│   delay       number (default 300ms)
│   maxWidth    number (default 240px)
│   disabled    boolean
├─ slots
│   default (pemicu)
└─ perilaku wajib
    tampil saat hover DAN focus (bukan hover saja)
    role="tooltip" + aria-describedby pada pemicu
    hilang saat blur, ESC, atau klik; tidak menangkap klik (pointer-events: none)
    z-index 30, Teleport ke #ui-overlay-root
```

Aturan pakai:

- **Wajib** pada: tombol ikon tanpa teks, tombol `disabled` (menjelaskan alasannya),
  sel tabel yang terpotong, singkatan status.
- **Bukan** untuk konten kaya (daftar, tombol, gambar) — itu `UiPopover`.
- Untuk kasus sederhana di dalam tabel (ratusan baris), pakai directive `v-tip="'teks'"`
  agar tidak membuat satu komponen per sel.

Contoh pemakaian:

```vue
<UiTooltip content="Hanya periode tertutup yang bisa ditarik">
  <UiActionButton resource="sup.dataset" action="create" label="Tarik dari Core" disabled />
</UiTooltip>
```

### 3.3 `UiConfirmDialog`

```text
UiConfirmDialog / useConfirm()
props:  modelValue, title, message, variant('brand'|'danger'), confirmLabel,
        cancelLabel, requireReason, reasonLabel, minLength, loading
emits:  update:modelValue, confirm(reason), cancel
```

```js
const ok = await confirm({ title: 'Kunci periode?', message: '…', variant: 'danger' })
const res = await confirmDanger({ title: 'Hapus karyawan?', requireReason: true })
if (res.ok) await api.delete(`/core/employee/${id}`, { reason: res.reason })
```

Alasan wajib dipakai untuk: hapus data, kunci/buka kunci payroll, tolak pengajuan,
batalkan cuti, dan setiap aksi yang mengubah data yang sudah final.

### 3.4 `UiDataTable` (perluasan dari yang ada)

Tambahan yang dibutuhkan agar dipakai 100+ halaman tanpa duplikasi:

| Fitur | Props | Catatan |
|---|---|---|
| Kolom dari pengaturan halaman | `pageKey` | menyambung ke `UiPageSettingsPanel`; kolom tersembunyi tidak dirender |
| Aksi baris | `#row-actions="{ row }"` | dibungkus `.ui-row-actions`, satu baris, rata kanan |
| Sort server-side | `sort`, `@sort` | klik header → emit, bukan sort lokal |
| Pilih semua (sebagian) | `selectable`, `selected`, `@update:selected` | checkbox `indeterminate` |
| Kepadatan | `dense` | target 1366×768 |
| Keadaan | `loading`, `error`, `emptyText` | skeleton / `UiErrorState` / `UiEmptyState` |
| Total & ringkasan | `footer` slot | "Menampilkan 1–20 dari 1.284" |
| Nomor baris | `rowNumber` | untuk laporan cetak |

Aturan: **selalu server-side** untuk data besar. Tidak ada tabel yang memuat seluruh isi
tabel database ke browser.

---

## 4. Pola halaman baku

Enam pola ini menutup hampir semua halaman. Halaman baru wajib mengikuti salah satunya.

**A. Halaman daftar**

```text
UiPageHeader (judul + aksi kanan)
UiCard
├── UiTableToolbar  (UiSearchInput · filter chips · UiExportMenu · tombol Tambah)
├── UiBulkBar       (muncul saat ada baris terpilih)
├── UiDataTable     (kolom + aksi baris + keadaan)
└── UiPagination    (+ ringkasan total)
```

**B. Halaman detail** — `UiPageHeader` + `UiTabs` + `UiCard` berisi `UiKvList` / `UiTimeline`;
aksi Edit/Hapus di kanan atas memakai `UiActionButton`.

**C. Formulir** — `UiModal` (pendek) atau `UiDrawer` (sedang) atau halaman (panjang);
di dalamnya `UiFormSection` → `UiField` → kontrol. Footer: `[Batal] [Simpan]`.

**D. Laporan** — `UiReportShell`: filter (periode + work base + grup) → `UiStatCard` ringkasan →
`UiDataTable` → `UiExportMenu`. Cetak lewat `UiPrintFrame`.

**E. Impor** — `UiStepper` + `UiImportWizard`: unggah → petakan kolom → pratinjau
(`UiImportPreviewTable`) → hasil (sukses/gagal + unduh baris gagal).

**F. Proses panjang** — tombol aksi → `UiProgressOverlay` (`processed/total`) → hasil di
`UiAlert` atau `UiToast`. Tidak ada halaman yang "membeku" tanpa penjelasan.

---

## 5. Konvensi teknis

| Hal | Aturan |
|---|---|
| Nama berkas | `PascalCase.vue`, prefix `Ui` untuk generik, nama domain untuk `components/domain/` |
| Folder | `components/{foundation,form,overlay,data,navigation,report,domain}/` |
| Registrasi | global lewat `components/index.js` (`installUi(app)`); halaman tidak mengimpor |
| Props | `modelValue` untuk v-model; boolean diawali `is/has/can` bila perlu; tanpa singkatan |
| Emits | `update:modelValue`, `close`, `submit`, `change` — bukan nama acak |
| Slot | nama per area: `header`, `footer`, `row-actions`, `empty`, `actions` |
| Teks | default Bahasa Indonesia, selalu bisa ditimpa props |
| Ikon | hanya Boxicons; tidak ada emoji di UI |
| Z-index | dropdown/popover **20** · tooltip **30** · drawer **40** · modal **50** · toast **60** |
| Teleport | semua overlay ke `#ui-overlay-root` (satu simpul di `App.vue`) |
| Fokus | overlay menangkap fokus, mengembalikan ke pemicu saat tutup |
| Angka | `font-variant-numeric: tabular-nums` (`.ui-num`), rata kanan di tabel |
| Tanggal | tampil `dd/mm/yyyy`; kirim ISO `yyyy-mm-dd` ke API |
| Uang | tampil `Rp 1.234.567`; kirim angka mentah |
| Kosong | `UiEmptyState`, bukan tabel kosong tanpa penjelasan |
| Gagal | `UiErrorState` + tombol coba lagi, bukan toast yang hilang |
| Muat | `UiSkeleton` untuk tabel/kartu; `UiSpinner` untuk aksi tombol |

---

## 6. Prioritas & fase

| Fase | Komponen yang harus ada |
|---|---|
| **F0** | `UiIcon`, `UiTooltip`, `UiPopover`, `UiMenu`, `UiButton` (final), `UiField`, `UiInput`, `UiSelect`, `UiCombobox`, `UiAlert`, `UiToastHost`, `useToast`, `usePermission`, `v-can`, `UiActionButton`, `UiPageHeader`, `UiCard`, `UiEmptyState`, `UiErrorState`, `UiSkeleton` |
| **F1** | `UiDataTable` (perluasan), `UiPagination`, `UiBulkBar`, `UiStatusBadge`, `UiChip`, `UiTabs`, `UiSearchInput`, `UiModal`, `UiConfirmDialog`, `useConfirm`, `useForm`, `useTable` |
| **F2** | `EngineToggle`, `WorkBaseSelect`, `UiEngineBadge`, `UiBranchBadge`, `UiPageSettingsPanel` |
| **F3** | `UiDrawer` (final), `UiKvList`, `UiStatCard`, `UiMoneyText`, `UiDateText`, halaman `Errors/ForbiddenPage` |
| **F4** | `UiDateInput`, `UiDateRangePicker`, `UiMonthPicker`, `UiPeriodPicker`, `UiTimeInput`, `UiNumberInput`, `UiMoneyInput`, `UiFileInput`, `UiStepper`, `UiEmployeePicker`, `UiTimeline` |
| **F5** | `UiImportWizard`, `UiImportPreviewTable`, `UiExportMenu`, `UiPrintFrame`, `UiReportShell`, `UiProgressOverlay`, `UiDatasetStatus`, `UiReconcileTable`, `UiFindingForm`, `UiTerbilang`, `UiApprovalActions`, `UiReasonDialog` |
| **F6** | `UiKanban`, `UiTreeView`, `UiPhotoUpload`, `UiSignaturePad`, `UiGlobalSearch`, `UiAccordion`, `UiAuditTrail` |

Aturan: **komponen dibuat saat halaman pertama yang membutuhkannya dikerjakan**, bukan
dikumpulkan di awal. Pengecualian: komponen di F0–F2 karena hampir semua halaman memakainya.

---

## 7. Checklist komponen baru

Sebelum sebuah komponen dianggap selesai:

- [ ] Tampil benar di **light & dark**, pada lebar **1366×768**
- [ ] Keyboard: Tab mencapai kontrol, ESC menutup overlay, Enter memicu aksi utama
- [ ] `aria-*` lengkap (label, role, `aria-describedby` untuk tooltip)
- [ ] `disabled` punya alasan yang terlihat (tooltip), bukan sekadar mati
- [ ] Tidak ada teks Indonesia yang tertanam mati di dalam markup tanpa props
- [ ] Tidak memanggil API, tidak membaca store global (kecuali `UiActionButton`)
- [ ] Ada contoh pemakaian di `design-system/index.html` (kitchen sink)
- [ ] Ada uji unit untuk logika non-visual (format, focus trap, normalisasi izin)

---

## 8. Yang sengaja tidak dibuat

| Tidak dibuat | Alasan |
|---|---|
| Design system kedua / CSS-in-JS | sudah ada `styles/tokens.css` + `components.css`; duplikasi = dua sumber kebenaran |
| Library UI berat (Vuetify, PrimeVue, Element) | konflik gaya dengan token yang sudah disepakati, dan menambah beban bundle |
| Tabel client-side untuk data besar | data cabang bisa ribuan baris; selalu server-side |
| Tooltip dengan konten kaya | itu `UiPopover`; tooltip harus tetap satu baris |
| Ikon dari CDN | font Boxicons lokal (sudah diputuskan di design system) |
| Komponen "serba bisa" dengan 30 props | pecah jadi dua komponen; lebih mudah dirawat |


