package employee

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/httpx"
)

const (
	maxPhotoBytes    = 2 << 20
	maxDocumentBytes = 10 << 20
)

var imageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

var documentTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"application/pdf": ".pdf",
}

var allowedDocumentTypes = map[string]bool{
	"ktp": true, "kk": true, "npwp": true, "bpjs": true, "ijazah": true,
	"transkrip": true, "sertifikat": true, "kontrak": true, "sk": true, "other": true,
}

type documentRow struct {
	ID                 int64
	UUID               string
	DocumentType       string
	DocumentNumber     sql.NullString
	Title              string
	Description        sql.NullString
	FileName           string
	FileSize           sql.NullString
	MimeType           sql.NullString
	IssueDate          sql.NullString
	ExpiryDate         sql.NullString
	IssuedBy           sql.NullString
	VerificationStatus string
	VerificationNotes  sql.NullString
	CreatedAt          sql.NullTime
	UpdatedAt          sql.NullTime
}

const documentSelect = `SELECT id, uuid, document_type, document_number, title, description,
		file_name, file_size, mime_type, to_char(issue_date, 'YYYY-MM-DD'),
		to_char(expiry_date, 'YYYY-MM-DD'), issued_by, verification_status,
		verification_notes, created_at, updated_at
	FROM employee_documents WHERE employee_id = $1 AND deleted_at IS NULL`

func scanDocument(scanner interface{ Scan(dest ...any) error }) (*documentRow, error) {
	row := &documentRow{}
	err := scanner.Scan(&row.ID, &row.UUID, &row.DocumentType, &row.DocumentNumber,
		&row.Title, &row.Description, &row.FileName, &row.FileSize, &row.MimeType,
		&row.IssueDate, &row.ExpiryDate, &row.IssuedBy, &row.VerificationStatus,
		&row.VerificationNotes, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) documentDTO(employeeID int64, row *documentRow) httpx.H {
	return httpx.H{
		"id":                  row.ID,
		"uuid":                row.UUID,
		"document_type":       row.DocumentType,
		"document_number":     nullString(row.DocumentNumber),
		"title":               row.Title,
		"description":         nullString(row.Description),
		"file_name":           row.FileName,
		"file_size":           nullString(row.FileSize),
		"mime_type":           nullString(row.MimeType),
		"issue_date":          nullString(row.IssueDate),
		"expiry_date":         nullString(row.ExpiryDate),
		"issued_by":           nullString(row.IssuedBy),
		"verification_status": row.VerificationStatus,
		"verification_notes":  nullString(row.VerificationNotes),
		"download_url": "/api/v1/core/employees/" + strconv.FormatInt(employeeID, 10) +
			"/documents/" + strconv.FormatInt(row.ID, 10) + "/berkas",
		"created_at": nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at": nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
	}
}

func (h *handler) listDocuments(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}

	rows, err := h.deps.DB.QueryContext(r.Context(),
		documentSelect+` ORDER BY document_type, created_at DESC`, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen karyawan.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 4)
	for rows.Next() {
		row, err := scanDocument(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca dokumen karyawan.")
			return
		}
		items = append(items, h.documentDTO(id, row))
	}
	httpx.Data(w, items)
}

func (h *handler) createDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal memuat karyawan.")
		}
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentBytes+1<<20)
	if err := r.ParseMultipartForm(maxDocumentBytes + 1<<20); err != nil {
		httpx.FieldError(w, map[string]string{"file": "Berkas terlalu besar atau tidak dapat dibaca."})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": "Berkas dokumen wajib diunggah."})
		return
	}
	defer file.Close()

	fields := map[string]string{}
	documentType := strings.TrimSpace(r.FormValue("document_type"))
	if !allowedDocumentTypes[documentType] {
		fields["document_type"] = "Jenis dokumen tidak dikenal."
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		fields["title"] = "Judul dokumen wajib diisi."
	} else if len([]rune(title)) > 200 {
		fields["title"] = "Judul maksimal 200 karakter."
	}
	issueDate, issueErr := optionalDate(r.FormValue("issue_date"))
	if issueErr != "" {
		fields["issue_date"] = issueErr
	}
	expiryDate, expiryErr := optionalDate(r.FormValue("expiry_date"))
	if expiryErr != "" {
		fields["expiry_date"] = expiryErr
	}
	if issueDate != "" && expiryDate != "" && expiryDate < issueDate {
		fields["expiry_date"] = "Tanggal berakhir tidak boleh sebelum tanggal terbit."
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	relative, storedName, size, mimeType, err := h.saveUpload(id, "documents", file, header.Filename, documentTypes, maxDocumentBytes)
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": err.Error()})
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var documentID int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO employee_documents
		(uuid, employee_id, document_type, document_number, title, description,
		 file_path, file_name, file_size, mime_type, issue_date, expiry_date, issued_by,
		 verification_status, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'pending', $13, $14) RETURNING id`,
		id, documentType, nullableForm(r.FormValue("document_number")), title,
		nullableForm(r.FormValue("description")), relative, storedName, strconv.FormatInt(size, 10),
		mimeType, nullableForm(issueDate), nullableForm(expiryDate),
		nullableForm(r.FormValue("issued_by")), actorID(r), actorID(r)).Scan(&documentID)
	if err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal menyimpan dokumen.")
		return
	}
	if err := h.record(r, tx, "create", "employee_document", documentID, nil, httpx.H{
		"employee_id": id, "document_type": documentType, "title": title,
		"file_name": storedName, "file_size": size,
	}); err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal mencatat audit dokumen.")
		return
	}
	if err := tx.Commit(); err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal menyimpan dokumen.")
		return
	}

	row, err := h.readDocument(r.Context(), id, documentID)
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen.")
		return
	}
	httpx.Created(w, h.documentDTO(id, row))
}

func (h *handler) readDocument(ctx context.Context, employeeID, documentID int64) (*documentRow, error) {
	return scanDocument(h.deps.DB.QueryRowContext(ctx,
		documentSelect+` AND id = $2`, employeeID, documentID))
}

func (h *handler) updateDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	documentID, ok := pathID(r, "did")
	if !ok {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	existing, err := h.readDocument(r.Context(), employeeID, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen.")
		return
	}

	var body struct {
		DocumentType      *string `json:"document_type"`
		DocumentNumber    *string `json:"document_number"`
		Title             *string `json:"title"`
		Description       *string `json:"description"`
		IssueDate         *string `json:"issue_date"`
		ExpiryDate        *string `json:"expiry_date"`
		IssuedBy          *string `json:"issued_by"`
		VerificationNotes *string `json:"verification_notes"`
	}
	if !decode(w, r, &body) {
		return
	}
	fields := map[string]string{}
	documentType := existing.DocumentType
	if body.DocumentType != nil {
		documentType = strings.TrimSpace(*body.DocumentType)
		if !allowedDocumentTypes[documentType] {
			fields["document_type"] = "Jenis dokumen tidak dikenal."
		}
	}
	title := existing.Title
	if body.Title != nil {
		title = strings.TrimSpace(*body.Title)
		if title == "" {
			fields["title"] = "Judul dokumen wajib diisi."
		}
	}
	issueDate := nullStringValue(existing.IssueDate)
	if body.IssueDate != nil {
		value, message := optionalDate(*body.IssueDate)
		if message != "" {
			fields["issue_date"] = message
		} else {
			issueDate = value
		}
	}
	expiryDate := nullStringValue(existing.ExpiryDate)
	if body.ExpiryDate != nil {
		value, message := optionalDate(*body.ExpiryDate)
		if message != "" {
			fields["expiry_date"] = message
		} else {
			expiryDate = value
		}
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	number := nullStringValue(existing.DocumentNumber)
	if body.DocumentNumber != nil {
		number = strings.TrimSpace(*body.DocumentNumber)
	}
	description := nullStringValue(existing.Description)
	if body.Description != nil {
		description = strings.TrimSpace(*body.Description)
	}
	issuedBy := nullStringValue(existing.IssuedBy)
	if body.IssuedBy != nil {
		issuedBy = strings.TrimSpace(*body.IssuedBy)
	}
	notes := nullStringValue(existing.VerificationNotes)
	if body.VerificationNotes != nil {
		notes = strings.TrimSpace(*body.VerificationNotes)
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_documents SET
		document_type = $1, document_number = $2, title = $3, description = $4,
		issue_date = $5, expiry_date = $6, issued_by = $7, verification_notes = $8,
		updated_by = $9, updated_at = NOW()
		WHERE id = $10 AND employee_id = $11 AND deleted_at IS NULL`,
		documentType, nullableForm(number), title, nullableForm(description),
		nullableForm(issueDate), nullableForm(expiryDate), nullableForm(issuedBy),
		nullableForm(notes), actorID(r), documentID, employeeID); err != nil {
		h.fail(w, err, "Gagal menyimpan dokumen.")
		return
	}
	if err := h.record(r, tx, "update", "employee_document", documentID, existing, body); err != nil {
		h.fail(w, err, "Gagal mencatat audit dokumen.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan dokumen.")
		return
	}

	row, err := h.readDocument(r.Context(), employeeID, documentID)
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen.")
		return
	}
	httpx.Data(w, h.documentDTO(employeeID, row))
}

func (h *handler) deleteDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	documentID, ok := pathID(r, "did")
	if !ok {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	var filePath string
	err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT file_path FROM employee_documents WHERE id = $1 AND employee_id = $2 AND deleted_at IS NULL`,
		documentID, employeeID).Scan(&filePath)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`DELETE FROM employee_documents WHERE id = $1 AND employee_id = $2`, documentID, employeeID); err != nil {
		h.fail(w, err, "Gagal menghapus dokumen.")
		return
	}
	if err := h.record(r, tx, "delete", "employee_document", documentID,
		httpx.H{"file_path": filePath, "employee_id": employeeID}, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit dokumen.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus dokumen.")
		return
	}
	_ = os.Remove(h.absolutePath(filePath))
	httpx.OK(w, "Dokumen dihapus.")
}

func (h *handler) downloadDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	documentID, ok := pathID(r, "did")
	if !ok {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	var filePath, fileName, mimeType string
	err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT file_path, file_name, COALESCE(mime_type,'application/octet-stream')
		 FROM employee_documents WHERE id = $1 AND employee_id = $2 AND deleted_at IS NULL`,
		documentID, employeeID).Scan(&filePath, &fileName, &mimeType)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Dokumen tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat dokumen.")
		return
	}
	h.servePrivate(w, r, filePath, fileName, mimeType)
}

/* --------------------------------------------------------------- foto -- */

func (h *handler) showPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	var photo sql.NullString
	err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT photo FROM employees WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&photo)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat foto karyawan.")
		return
	}
	if !photo.Valid || photo.String == "" {
		httpx.NotFound(w, "Karyawan belum punya foto.")
		return
	}
	h.servePrivate(w, r, photo.String, "foto.jpg", "")
}

func (h *handler) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal memuat karyawan.")
		}
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes+1<<20)
	if err := r.ParseMultipartForm(maxPhotoBytes + 1<<20); err != nil {
		httpx.FieldError(w, map[string]string{"file": "Berkas terlalu besar atau tidak dapat dibaca."})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": "Foto wajib diunggah."})
		return
	}
	defer file.Close()

	relative, _, _, _, err := h.saveUpload(id, "photo", file, header.Filename, imageTypes, maxPhotoBytes)
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": err.Error()})
		return
	}

	var old sql.NullString
	_ = h.deps.DB.QueryRowContext(r.Context(),
		`SELECT photo FROM employees WHERE id = $1`, id).Scan(&old)
	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE employees SET photo = $1, updated_by = $2, updated_at = NOW() WHERE id = $3`,
		relative, actorID(r), id); err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal menyimpan foto.")
		return
	}
	if err := h.record(r, tx, "update", "employee", id,
		httpx.H{"photo": nullString(old)}, httpx.H{"photo": relative}); err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal mencatat audit foto.")
		return
	}
	if err := tx.Commit(); err != nil {
		_ = os.Remove(h.absolutePath(relative))
		h.fail(w, err, "Gagal menyimpan foto.")
		return
	}
	if old.Valid && old.String != "" {
		_ = os.Remove(h.absolutePath(old.String))
	}
	httpx.Data(w, httpx.H{"photo_url": "/api/v1/core/employees/" + strconv.FormatInt(id, 10) + "/photo"})
}

func (h *handler) deletePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	var old sql.NullString
	err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT photo FROM employees WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&old)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat foto.")
		return
	}
	if !old.Valid || old.String == "" {
		httpx.OK(w, "Tidak ada foto untuk dihapus.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE employees SET photo = NULL, updated_by = $1, updated_at = NOW() WHERE id = $2`,
		actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus foto.")
		return
	}
	if err := h.record(r, tx, "update", "employee", id,
		httpx.H{"photo": old.String}, httpx.H{"photo": nil}); err != nil {
		h.fail(w, err, "Gagal mencatat audit foto.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus foto.")
		return
	}
	_ = os.Remove(h.absolutePath(old.String))
	httpx.OK(w, "Foto dihapus.")
}

/* ------------------------------------------------------------ berkas -- */

// saveUpload menyimpan berkas unggahan ke folder privat karyawan.
func (h *handler) saveUpload(employeeID int64, kind string, file io.Reader, originalName string,
	allowed map[string]string, limit int64) (string, string, int64, string, error) {
	head := make([]byte, 512)
	read, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", "", 0, "", fmt.Errorf("Berkas tidak dapat dibaca.")
	}
	mimeType := http.DetectContentType(head[:read])
	ext, ok := allowed[mimeType]
	if !ok {
		return "", "", 0, "", fmt.Errorf("Jenis berkas tidak diizinkan (hanya JPG, PNG, atau PDF).")
	}

	name := safeFileName(originalName)
	if name == "" {
		name = kind + ext
	}
	relative := filepath.ToSlash(filepath.Join("private", "employees",
		strconv.FormatInt(employeeID, 10), kind,
		fmt.Sprintf("%d-%s%s", time.Now().UnixNano(), randomToken(6), ext)))
	absolute := h.absolutePath(relative)
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		return "", "", 0, "", fmt.Errorf("Folder berkas tidak dapat dibuat.")
	}

	target, err := os.Create(absolute)
	if err != nil {
		return "", "", 0, "", fmt.Errorf("Berkas tidak dapat disimpan.")
	}
	defer target.Close()
	if _, err := target.Write(head[:read]); err != nil {
		return "", "", 0, "", fmt.Errorf("Berkas tidak dapat disimpan.")
	}
	written, err := io.Copy(target, io.LimitReader(file, limit-int64(read)+1))
	if err != nil {
		return "", "", 0, "", fmt.Errorf("Berkas tidak dapat disimpan.")
	}
	size := written + int64(read)
	if size > limit {
		target.Close()
		_ = os.Remove(absolute)
		return "", "", 0, "", fmt.Errorf("Ukuran berkas melebihi batas.")
	}
	return relative, name, size, mimeType, nil
}

func (h *handler) absolutePath(relative string) string {
	clean := filepath.ToSlash(filepath.Clean("/" + strings.TrimPrefix(relative, "/")))
	return filepath.Join(h.deps.Cfg.StorageDir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
}

func (h *handler) servePrivate(w http.ResponseWriter, r *http.Request, relative, fileName, mimeType string) {
	original := relative
	clean, err := h.privatePath(original)
	if err != nil {
		httpx.NotFound(w, "Berkas tidak ditemukan.")
		return
	}
	absolute := h.absolutePath(clean)
	file, err := os.Open(absolute)
	if err != nil {
		httpx.NotFound(w, "Berkas tidak ditemukan.")
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		httpx.NotFound(w, "Berkas tidak ditemukan.")
		return
	}
	if mimeType == "" {
		mimeType = mimeByExtension(absolute)
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeHeaderName(fileName)+`"`)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, fileName, info.ModTime(), file)
}

func (h *handler) privatePath(relative string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean("/" + strings.TrimPrefix(relative, "/")))
	if !strings.HasPrefix(clean, "/private/") {
		return "", fmt.Errorf("path berkas tidak sah")
	}
	return strings.TrimPrefix(clean, "/"), nil
}

func mimeByExtension(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".pdf":
		return "application/pdf"
	}
	return "application/octet-stream"
}

func safeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, `"`, "")
	name = strings.ReplaceAll(name, "\n", "")
	if name == "." || name == "/" {
		return ""
	}
	return name
}

func safeHeaderName(name string) string {
	name = safeFileName(name)
	if name == "" {
		name = "berkas"
	}
	return name
}

func optionalDate(raw string) (string, string) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", ""
	}
	parsed, ok := parseDate(value)
	if !ok {
		return "", "Tanggal tidak valid (YYYY-MM-DD)."
	}
	return parsed.Format("2006-01-02"), ""
}

func nullableForm(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func nullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func randomToken(size int) string {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buffer)
}
