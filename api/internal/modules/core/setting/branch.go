package setting

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/httpx"
)

// branchRow adalah satu baris tabel `branch` beserta nama pengubah terakhir.
type branchRow struct {
	ID            int64
	Code          string
	CompanyName   sql.NullString
	Name          string
	Timezone      string
	Address       sql.NullString
	Phone         sql.NullString
	Email         sql.NullString
	Website       sql.NullString
	NPWP          sql.NullString
	PicName       sql.NullString
	HRManagerName sql.NullString
	PicSignature  sql.NullString
	LogoPath      sql.NullString
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
}

// Batas unggah: logo dipakai di kop dokumen, tanda tangan hanya goresan tipis.
const (
	maxLogoBytes      = 2 << 20 // 2 MB
	maxSignatureBytes = 1 << 20 // 1 MB
)

// imageTypes memetakan hasil deteksi isi berkas ke ekstensi. Ekstensi tidak
// dipercaya dari nama berkas: yang menentukan adalah isinya.
var imageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

const branchSelect = `SELECT b.id, b.code, b.company_name, b.name, b.timezone, b.address, b.phone,
		b.email, b.website, b.npwp, b.pic_name, b.hr_manager_name, b.pic_signature_path,
		b.logo_path, b.updated_at, b.updated_by, u.name
	FROM branch b
	LEFT JOIN users u ON u.id = b.updated_by`

func (h *handler) readBranch(ctx context.Context) (branchRow, error) {
	var row branchRow
	err := h.deps.DB.QueryRowContext(ctx, branchSelect+` ORDER BY b.id LIMIT 1`).
		Scan(&row.ID, &row.Code, &row.CompanyName, &row.Name, &row.Timezone, &row.Address,
			&row.Phone, &row.Email, &row.Website, &row.NPWP, &row.PicName, &row.HRManagerName,
			&row.PicSignature, &row.LogoPath, &row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName)
	return row, err
}

// branchOrFail membaca baris cabang dan sudah membalas sendiri bila gagal.
func (h *handler) branchOrFail(w http.ResponseWriter, r *http.Request) (branchRow, bool) {
	row, err := h.readBranch(r.Context())
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "branch_missing",
			"Identitas cabang belum ada di database. Jalankan migrasi 0030_seed_branch.sql.")
		return branchRow{}, false
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca profil cabang.")
		return branchRow{}, false
	}
	return row, true
}

// branchDTO adalah bentuk JSON yang dipakai halaman profil cabang. Nilai
// kosong dikirim sebagai null supaya form tahu bedanya "kosong" dan "tidak ada".
func (h *handler) branchDTO(row branchRow) httpx.H {
	var updatedAt any
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time.In(h.deps.Cfg.Location()).Format("2006-01-02 15:04")
	}
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}

	return httpx.H{
		"id":                 row.ID,
		"code":               row.Code,
		"company_name":       nullString(row.CompanyName),
		"name":               row.Name,
		"timezone":           row.Timezone,
		"address":            nullString(row.Address),
		"phone":              nullString(row.Phone),
		"email":              nullString(row.Email),
		"website":            nullString(row.Website),
		"npwp":               nullString(row.NPWP),
		"pic_name":           nullString(row.PicName),
		"hr_manager_name":    nullString(row.HRManagerName),
		"pic_signature_path": nullString(row.PicSignature),
		"pic_signature_url":  storedURL(row.PicSignature.String),
		"logo_path":          nullString(row.LogoPath),
		"logo_url":           storedURL(row.LogoPath.String),
		// Ikatan dengan .env ditampilkan di layar: kode cabang bukan sesuatu
		// yang boleh diubah dari UI, ia pengaman saat server start.
		"env": httpx.H{
			"branch_id": h.deps.Cfg.BranchID,
			"timezone":  h.deps.Cfg.Timezone,
			"matches":   row.Code == h.deps.Cfg.BranchID,
		},
		"updated_at": updatedAt,
		"updated_by": updatedBy,
	}
}

func nullString(value sql.NullString) any {
	if !value.Valid || value.String == "" {
		return nil
	}
	return value.String
}

// storedURL mengubah path relatif di storage menjadi URL yang disajikan router.
// Pemisah Windows ikut dirapikan supaya nilai lama tetap menghasilkan URL sah.
func storedURL(stored string) string {
	if stored == "" {
		return ""
	}
	normalized := strings.ReplaceAll(stored, `\`, "/")
	clean := path.Clean("/" + normalized)
	return "/storage/" + strings.TrimPrefix(clean, "/")
}

func (h *handler) getBranch(w http.ResponseWriter, r *http.Request) {
	row, ok := h.branchOrFail(w, r)
	if !ok {
		return
	}
	httpx.Data(w, h.branchDTO(row))
}

func (h *handler) updateBranch(w http.ResponseWriter, r *http.Request) {
	var input branchUpdate
	if !decode(w, r, &input) {
		return
	}

	cols, fields := normalizeBranch(input)
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	if len(cols) == 0 {
		httpx.FieldError(w, map[string]string{"body": "Tidak ada data yang diubah."})
		return
	}

	sets := make([]string, 0, len(cols)+2)
	args := make([]any, 0, len(cols)+3)
	for _, col := range cols {
		args = append(args, col.Value)
		sets = append(sets, fmt.Sprintf("%s = $%d", col.Name, len(args)))
	}
	args = append(args, actor(r))
	sets = append(sets, fmt.Sprintf("updated_by = $%d", len(args)), "updated_at = NOW()")
	args = append(args, h.deps.Cfg.BranchID)
	codeMark := fmt.Sprintf("$%d", len(args))

	if _, err := h.deps.DB.ExecContext(r.Context(),
		`UPDATE branch SET `+strings.Join(sets, ", ")+` WHERE code = `+codeMark, args...); err != nil {
		h.fail(w, err, "Gagal menyimpan profil cabang.")
		return
	}

	row, ok := h.branchOrFail(w, r)
	if !ok {
		return
	}
	httpx.Data(w, h.branchDTO(row))
}

/* ---------------------------------------------------------------- gambar -- */

// imageUpload menjelaskan satu berkas gambar yang boleh masuk ke storage.
type imageUpload struct {
	Folder   string // subfolder di STORAGE_DIR, mis. "branch"
	Prefix   string // awalan nama berkas, mis. "logo-"
	MaxBytes int64
	Label    string // dipakai di pesan validasi, mis. "Logo"
	Field    string // nama field multipart; kosong = "file"
}

// saveImage membaca satu berkas gambar dari request multipart, memvalidasi
// jenis dan ukurannya, lalu menyimpannya di STORAGE_DIR/<Folder>.
// Mengembalikan path relatif yang siap disimpan ke database.
func (h *handler) saveImage(w http.ResponseWriter, r *http.Request, opts imageUpload) (string, bool) {
	if opts.Field == "" {
		opts.Field = "file"
	}
	label := opts.Label
	if label == "" {
		label = "Berkas"
	}
	// Ruang tambahan untuk header multipart; ukuran berkas sendiri diperiksa
	// lagi setelah header terbaca.
	r.Body = http.MaxBytesReader(w, r.Body, opts.MaxBytes+(512<<10))
	if err := r.ParseMultipartForm(opts.MaxBytes); err != nil {
		httpx.FieldError(w, map[string]string{
			"file": fmt.Sprintf("%s tidak terbaca atau lebih dari %d MB.", label, opts.MaxBytes>>20),
		})
		return "", false
	}

	file, header, err := r.FormFile(opts.Field)
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": "Pilih berkas " + strings.ToLower(label) + " lebih dulu."})
		return "", false
	}
	defer file.Close()

	if header.Size > opts.MaxBytes {
		httpx.FieldError(w, map[string]string{
			"file": fmt.Sprintf("%s maksimal %d MB.", label, opts.MaxBytes>>20),
		})
		return "", false
	}

	head := make([]byte, 512)
	read, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		h.fail(w, err, "Gagal membaca berkas "+strings.ToLower(label)+".")
		return "", false
	}
	extension, allowed := imageTypes[http.DetectContentType(head[:read])]
	if !allowed {
		httpx.FieldError(w, map[string]string{
			"file": label + " harus berupa gambar PNG, JPG, atau WebP.",
		})
		return "", false
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		h.fail(w, err, "Gagal membaca berkas "+strings.ToLower(label)+".")
		return "", false
	}

	dir := filepath.Join(h.deps.Cfg.StorageDir, opts.Folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		h.fail(w, err, "Gagal menyiapkan folder "+strings.ToLower(label)+".")
		return "", false
	}

	// Tulis ke berkas sementara lalu ganti nama: gambar yang gagal di tengah
	// jalan tidak boleh meninggalkan berkas setengah jadi yang dirujuk DB.
	temp, err := os.CreateTemp(dir, opts.Prefix+"*"+extension)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan "+strings.ToLower(label)+".")
		return "", false
	}
	written, copyErr := io.Copy(temp, io.LimitReader(file, opts.MaxBytes+1))
	closeErr := temp.Close()
	if copyErr != nil || closeErr != nil || written > opts.MaxBytes {
		_ = os.Remove(temp.Name())
		if written > opts.MaxBytes {
			httpx.FieldError(w, map[string]string{
				"file": fmt.Sprintf("%s maksimal %d MB.", label, opts.MaxBytes>>20),
			})
			return "", false
		}
		h.fail(w, errors.Join(copyErr, closeErr), "Gagal menyimpan "+strings.ToLower(label)+".")
		return "", false
	}

	name := fmt.Sprintf("%s%d%s", opts.Prefix, time.Now().UnixNano(), extension)
	target := filepath.Join(dir, name)
	if err := os.Rename(temp.Name(), target); err != nil {
		_ = os.Remove(temp.Name())
		h.fail(w, err, "Gagal menyimpan "+strings.ToLower(label)+".")
		return "", false
	}
	return path.Join(opts.Folder, name), true
}

func (h *handler) uploadLogo(w http.ResponseWriter, r *http.Request) {
	stored, ok := h.saveImage(w, r, imageUpload{
		Folder:   "branch",
		Prefix:   "logo-",
		MaxBytes: maxLogoBytes,
		Label:    "Logo",
	})
	if !ok {
		return
	}
	h.replaceImage(w, r, "logo_path", stored)
}

func (h *handler) deleteLogo(w http.ResponseWriter, r *http.Request) {
	h.clearImage(w, r, "logo_path", func(row branchRow) string { return row.LogoPath.String })
}

func (h *handler) uploadSignature(w http.ResponseWriter, r *http.Request) {
	stored, ok := h.saveImage(w, r, imageUpload{
		Folder:   "branch",
		Prefix:   "signature-",
		MaxBytes: maxSignatureBytes,
		Label:    "Tanda tangan",
	})
	if !ok {
		return
	}
	h.replaceImage(w, r, "pic_signature_path", stored)
}

func (h *handler) deleteSignature(w http.ResponseWriter, r *http.Request) {
	h.clearImage(w, r, "pic_signature_path", func(row branchRow) string { return row.PicSignature.String })
}

// replaceImage mencatat path gambar baru ke kolom `column`, lalu menghapus
// berkas lama supaya storage tidak menumpuk gambar yang tidak dipakai lagi.
func (h *handler) replaceImage(w http.ResponseWriter, r *http.Request, column, stored string) {
	previous, _ := h.readBranch(r.Context())
	if _, err := h.deps.DB.ExecContext(r.Context(),
		`UPDATE branch SET `+column+` = $1, updated_by = $2, updated_at = NOW() WHERE code = $3`,
		stored, actor(r), h.deps.Cfg.BranchID); err != nil {
		h.removeStoredFile(stored)
		h.fail(w, err, "Gagal menyimpan gambar.")
		return
	}
	if column == "pic_signature_path" {
		h.removeStoredFile(previous.PicSignature.String)
	} else {
		h.removeStoredFile(previous.LogoPath.String)
	}

	row, ok := h.branchOrFail(w, r)
	if !ok {
		return
	}
	httpx.Data(w, h.branchDTO(row))
}

// clearImage mengosongkan kolom gambar dan menghapus berkasnya.
func (h *handler) clearImage(w http.ResponseWriter, r *http.Request, column string, read func(branchRow) string) {
	previous, ok := h.branchOrFail(w, r)
	if !ok {
		return
	}
	if current := read(previous); current != "" {
		if _, err := h.deps.DB.ExecContext(r.Context(),
			`UPDATE branch SET `+column+` = NULL, updated_by = $1, updated_at = NOW() WHERE code = $2`,
			actor(r), h.deps.Cfg.BranchID); err != nil {
			h.fail(w, err, "Gagal menghapus gambar.")
			return
		}
		h.removeStoredFile(current)
	}

	row, ok := h.branchOrFail(w, r)
	if !ok {
		return
	}
	httpx.Data(w, h.branchDTO(row))
}

// removeStoredFile menghapus berkas di dalam folder storage. Path di luar
// storage diabaikan: nilai kolom tidak boleh dipakai untuk menghapus berkas
// lain di mesin ini.
func (h *handler) removeStoredFile(stored string) {
	if stored == "" {
		return
	}
	root := filepath.Clean(h.deps.Cfg.StorageDir)
	target := filepath.Join(root, filepath.FromSlash(stored))
	outside, err := filepath.Rel(root, target)
	if err != nil || outside == ".." || strings.HasPrefix(outside, ".."+string(os.PathSeparator)) {
		return
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		log.Printf("setting: hapus berkas lama: %v", err)
	}
}
