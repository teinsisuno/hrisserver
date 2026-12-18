package employee

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/hris-majalengka/api/internal/httpx"
)

type familyRow struct {
	ID                 int64
	Relation           string
	Name               string
	Gender             sql.NullString
	NIK                sql.NullString
	DateOfBirth        sql.NullString
	Education          sql.NullString
	Occupation         sql.NullString
	IsDependent        bool
	IsEmergencyContact bool
	EmergencyPhone     sql.NullString
	CreatedAt          sql.NullTime
	UpdatedAt          sql.NullTime
}

const familySelect = `SELECT id, relation, name, gender, nik,
		to_char(date_of_birth, 'YYYY-MM-DD'), education, occupation,
		is_dependent, is_emergency_contact, emergency_phone, created_at, updated_at
	FROM employee_families WHERE employee_id = $1 AND deleted_at IS NULL`

func scanFamily(scanner interface{ Scan(dest ...any) error }) (*familyRow, error) {
	row := &familyRow{}
	err := scanner.Scan(&row.ID, &row.Relation, &row.Name, &row.Gender, &row.NIK,
		&row.DateOfBirth, &row.Education, &row.Occupation, &row.IsDependent,
		&row.IsEmergencyContact, &row.EmergencyPhone, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) familyDTO(row *familyRow) httpx.H {
	return httpx.H{
		"id":                   row.ID,
		"relation":             row.Relation,
		"name":                 row.Name,
		"gender":               nullString(row.Gender),
		"nik":                  nullString(row.NIK),
		"date_of_birth":        nullString(row.DateOfBirth),
		"education":            nullString(row.Education),
		"occupation":           nullString(row.Occupation),
		"is_dependent":         row.IsDependent,
		"is_emergency_contact": row.IsEmergencyContact,
		"emergency_phone":      nullString(row.EmergencyPhone),
		"created_at":           nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":           nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
	}
}

func (h *handler) listFamilies(w http.ResponseWriter, r *http.Request) {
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

	rows, err := h.deps.DB.QueryContext(r.Context(), familySelect+
		` ORDER BY array_position(ARRAY['spouse','child','parent','sibling','other']::text[], relation), name`, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat keluarga karyawan.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 4)
	for rows.Next() {
		row, err := scanFamily(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca keluarga karyawan.")
			return
		}
		items = append(items, h.familyDTO(row))
	}
	httpx.Data(w, items)
}

func (h *handler) createFamily(w http.ResponseWriter, r *http.Request) {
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
	var body familyBody
	if !decode(w, r, &body) {
		return
	}
	in, fields, err := h.validateFamily(body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa keluarga.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	familyID, err := insertFamily(r.Context(), tx, id, in, actorID(r))
	if err != nil {
		h.fail(w, err, "Gagal menyimpan keluarga.")
		return
	}
	if err := h.record(r, tx, "create", "employee_family", familyID, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit keluarga.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan keluarga.")
		return
	}

	row, err := h.readFamily(r.Context(), id, familyID)
	if err != nil {
		h.fail(w, err, "Gagal memuat keluarga.")
		return
	}
	httpx.Created(w, h.familyDTO(row))
}

func (h *handler) readFamily(ctx context.Context, employeeID, familyID int64) (*familyRow, error) {
	return scanFamily(h.deps.DB.QueryRowContext(ctx,
		familySelect+` AND id = $2`, employeeID, familyID))
}

func (h *handler) updateFamily(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	familyID, ok := pathID(r, "fid")
	if !ok {
		httpx.NotFound(w, "Anggota keluarga tidak ditemukan.")
		return
	}
	existing, err := h.readFamily(r.Context(), employeeID, familyID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Anggota keluarga tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat keluarga.")
		return
	}

	var body familyBody
	if !decode(w, r, &body) {
		return
	}
	body = overlayFamily(body, existing)
	in, fields, err := h.validateFamily(body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa keluarga.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_families SET
		relation = $1, name = $2, gender = $3, nik = $4, date_of_birth = $5, education = $6,
		occupation = $7, is_dependent = $8, is_emergency_contact = $9, emergency_phone = $10,
		updated_by = $11, updated_at = NOW()
		WHERE id = $12 AND employee_id = $13 AND deleted_at IS NULL`,
		in.Relation, in.Name, in.Gender, in.NIK, in.DateOfBirth, in.Education,
		in.Occupation, in.IsDependent, in.IsEmergencyContact, in.EmergencyPhone,
		actorID(r), familyID, employeeID); err != nil {
		h.fail(w, err, "Gagal menyimpan keluarga.")
		return
	}
	if err := h.record(r, tx, "update", "employee_family", familyID, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit keluarga.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan keluarga.")
		return
	}

	row, err := h.readFamily(r.Context(), employeeID, familyID)
	if err != nil {
		h.fail(w, err, "Gagal memuat keluarga.")
		return
	}
	httpx.Data(w, h.familyDTO(row))
}

func overlayFamily(body familyBody, existing *familyRow) familyBody {
	if body.Relation == nil {
		value := existing.Relation
		body.Relation = &value
	}
	if body.Name == nil {
		value := existing.Name
		body.Name = &value
	}
	if body.Gender == nil {
		body.Gender = stringPtr(existing.Gender)
	}
	if body.NIK == nil {
		body.NIK = stringPtr(existing.NIK)
	}
	if body.DateOfBirth == nil {
		body.DateOfBirth = stringPtr(existing.DateOfBirth)
	}
	if body.Education == nil {
		body.Education = stringPtr(existing.Education)
	}
	if body.Occupation == nil {
		body.Occupation = stringPtr(existing.Occupation)
	}
	if body.IsDependent == nil {
		value := existing.IsDependent
		body.IsDependent = &value
	}
	if body.IsEmergencyContact == nil {
		value := existing.IsEmergencyContact
		body.IsEmergencyContact = &value
	}
	if body.EmergencyPhone == nil {
		body.EmergencyPhone = stringPtr(existing.EmergencyPhone)
	}
	return body
}

func (h *handler) deleteFamily(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	familyID, ok := pathID(r, "fid")
	if !ok {
		httpx.NotFound(w, "Anggota keluarga tidak ditemukan.")
		return
	}
	existing, err := h.readFamily(r.Context(), employeeID, familyID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Anggota keluarga tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat keluarga.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`DELETE FROM employee_families WHERE id = $1 AND employee_id = $2`, familyID, employeeID); err != nil {
		h.fail(w, err, "Gagal menghapus keluarga.")
		return
	}
	if err := h.record(r, tx, "delete", "employee_family", familyID, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit keluarga.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus keluarga.")
		return
	}
	httpx.OK(w, "Anggota keluarga dihapus.")
}
