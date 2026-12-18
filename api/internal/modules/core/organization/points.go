package organization

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

type pointRow struct {
	ID            int64
	UUID          string
	WorkBaseID    int64
	Name          string
	Latitude      sql.NullFloat64
	Longitude     sql.NullFloat64
	RadiusMeters  sql.NullInt64
	IsPrimary     bool
	IsActive      bool
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
}

type pointPayload struct {
	Name         *string       `json:"name"`
	Latitude     nullableFloat `json:"latitude"`
	Longitude    nullableFloat `json:"longitude"`
	RadiusMeters *int          `json:"radius_meters"`
	IsPrimary    *bool         `json:"is_primary"`
	IsActive     *bool         `json:"is_active"`
}

type nullableFloat struct {
	Set   bool
	Value *float64
}

func (n *nullableFloat) UnmarshalJSON(body []byte) error {
	n.Set = true
	if string(body) == "null" {
		n.Value = nil
		return nil
	}
	var value float64
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type pointInput struct {
	Name         string
	Latitude     *float64
	Longitude    *float64
	RadiusMeters int
	IsPrimary    bool
	IsActive     bool
}

const pointSelect = `SELECT p.id, p.uuid, p.work_base_id, p.name, p.latitude, p.longitude,
		p.radius_meters, p.is_primary, p.is_active, p.created_at, p.updated_at,
		p.updated_by, u.name
	FROM work_base_points p
	LEFT JOIN users u ON u.id = p.updated_by`

func (h *handler) workBaseExists(ctx context.Context, id int64) (bool, error) {
	var count int
	err := h.deps.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM work_bases WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&count)
	return count > 0, err
}

func (h *handler) readPoint(ctx context.Context, workBaseID, id int64) (*pointRow, error) {
	row := &pointRow{}
	err := h.deps.DB.QueryRowContext(ctx, pointSelect+
		` WHERE p.id = $1 AND p.work_base_id = $2 AND p.deleted_at IS NULL`, id, workBaseID).
		Scan(&row.ID, &row.UUID, &row.WorkBaseID, &row.Name, &row.Latitude, &row.Longitude,
			&row.RadiusMeters, &row.IsPrimary, &row.IsActive, &row.CreatedAt, &row.UpdatedAt,
			&row.UpdatedBy, &row.UpdatedByName)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) pointDTO(row *pointRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	var latitude, longitude any
	if row.Latitude.Valid {
		latitude = row.Latitude.Float64
	}
	if row.Longitude.Valid {
		longitude = row.Longitude.Float64
	}
	radius := any(nil)
	if row.RadiusMeters.Valid {
		radius = row.RadiusMeters.Int64
	}
	return httpx.H{
		"id":            row.ID,
		"uuid":          row.UUID,
		"work_base_id":  row.WorkBaseID,
		"name":          row.Name,
		"latitude":      latitude,
		"longitude":     longitude,
		"radius_meters": radius,
		"is_primary":    row.IsPrimary,
		"is_active":     row.IsActive,
		"created_at":    nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":    nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":    updatedBy,
	}
}

func (h *handler) listPoints(w http.ResponseWriter, r *http.Request) {
	workBaseID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	exists, err := h.workBaseExists(r.Context(), workBaseID)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa work base.")
		return
	}
	if !exists {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}

	where := `p.work_base_id = $1 AND p.deleted_at IS NULL`
	args := []any{workBaseID}
	status, ok := statusClause("p", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}
	where += status
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	if search != "" {
		mark := nextMark(&args, likePattern(search))
		where += ` AND p.name ILIKE ` + mark
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), pointSelect+` WHERE `+where+
		` ORDER BY p.is_primary DESC, p.name, p.id`, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat titik absen.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 8)
	for rows.Next() {
		row := &pointRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.WorkBaseID, &row.Name, &row.Latitude,
			&row.Longitude, &row.RadiusMeters, &row.IsPrimary, &row.IsActive,
			&row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName); err != nil {
			h.fail(w, err, "Gagal membaca titik absen.")
			return
		}
		items = append(items, h.pointDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca titik absen.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) validatePoint(ctx context.Context, raw pointPayload, existing *pointRow,
	workBaseID int64) (pointInput, map[string]string, error) {
	fields := map[string]string{}
	in := pointInput{RadiusMeters: 100, IsActive: true}
	if existing != nil {
		in = pointInput{
			Name:         existing.Name,
			RadiusMeters: 100,
			IsPrimary:    existing.IsPrimary,
			IsActive:     existing.IsActive,
		}
		if existing.Latitude.Valid {
			value := existing.Latitude.Float64
			in.Latitude = &value
		}
		if existing.Longitude.Valid {
			value := existing.Longitude.Float64
			in.Longitude = &value
		}
		if existing.RadiusMeters.Valid {
			in.RadiusMeters = int(existing.RadiusMeters.Int64)
		}
	}

	if raw.Name != nil {
		name := strings.TrimSpace(*raw.Name)
		switch {
		case name == "":
			fields["name"] = "Nama titik wajib diisi."
		case utf8.RuneCountInString(name) > 255:
			fields["name"] = "Nama titik maksimal 255 karakter."
		default:
			in.Name = name
		}
	} else if existing == nil {
		fields["name"] = "Nama titik wajib diisi."
	}

	if raw.Latitude.Set {
		in.Latitude = raw.Latitude.Value
	}
	if raw.Longitude.Set {
		in.Longitude = raw.Longitude.Value
	}
	if (in.Latitude == nil) != (in.Longitude == nil) {
		fields["latitude"] = "Lintang dan bujur harus diisi bersama."
		fields["longitude"] = "Lintang dan bujur harus diisi bersama."
	}
	if in.Latitude != nil && (*in.Latitude < -90 || *in.Latitude > 90) {
		fields["latitude"] = "Lintang harus antara -90 dan 90."
	}
	if in.Longitude != nil && (*in.Longitude < -180 || *in.Longitude > 180) {
		fields["longitude"] = "Bujur harus antara -180 dan 180."
	}

	if raw.RadiusMeters != nil {
		if *raw.RadiusMeters < 10 || *raw.RadiusMeters > 5000 {
			fields["radius_meters"] = "Radius harus 10–5000 meter."
		} else {
			in.RadiusMeters = *raw.RadiusMeters
		}
	}

	if raw.IsPrimary != nil {
		in.IsPrimary = *raw.IsPrimary
	}
	if raw.IsActive != nil {
		in.IsActive = *raw.IsActive
	}
	if !in.IsActive {
		in.IsPrimary = false
	}

	if in.Name != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM work_base_points
			WHERE work_base_id = $1 AND name = $2 AND deleted_at IS NULL`
		args := []any{workBaseID, in.Name}
		if existing != nil {
			query += ` AND id <> ` + nextMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["name"] = "Nama titik sudah dipakai pada work base ini."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createPoint(w http.ResponseWriter, r *http.Request) {
	workBaseID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	exists, err := h.workBaseExists(r.Context(), workBaseID)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa work base.")
		return
	}
	if !exists {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}

	var raw pointPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validatePoint(r.Context(), raw, nil, workBaseID)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa titik absen.")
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

	var active int
	if err := tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM work_base_points
		 WHERE work_base_id = $1 AND is_active = TRUE AND deleted_at IS NULL`, workBaseID).Scan(&active); err != nil {
		h.fail(w, err, "Gagal memeriksa titik absen aktif.")
		return
	}
	if active == 0 {
		in.IsPrimary = true
	}
	if in.IsPrimary {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_base_points SET is_primary = FALSE WHERE work_base_id = $1 AND is_primary = TRUE`,
			workBaseID); err != nil {
			h.fail(w, err, "Gagal mengatur titik utama.")
			return
		}
	}

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO work_base_points
		(uuid, work_base_id, name, latitude, longitude, radius_meters, is_primary, is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		workBaseID, in.Name, in.Latitude, in.Longitude, in.RadiusMeters, in.IsPrimary,
		in.IsActive, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan titik absen.")
		return
	}
	if err := h.record(r, tx, "create", "work_base_point", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit titik absen.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan titik absen.")
		return
	}

	row, err := h.readPoint(r.Context(), workBaseID, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat titik absen.")
		return
	}
	httpx.Created(w, h.pointDTO(row))
}

func (h *handler) updatePoint(w http.ResponseWriter, r *http.Request) {
	workBaseID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	id, ok := pathID(r, "pointId")
	if !ok {
		httpx.NotFound(w, "Titik absen tidak ditemukan.")
		return
	}
	existing, err := h.readPoint(r.Context(), workBaseID, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Titik absen tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat titik absen.")
		return
	}

	var raw pointPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validatePoint(r.Context(), raw, existing, workBaseID)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa titik absen.")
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

	if in.IsPrimary {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_base_points SET is_primary = FALSE
			 WHERE work_base_id = $1 AND id <> $2 AND is_primary = TRUE`, workBaseID, id); err != nil {
			h.fail(w, err, "Gagal mengatur titik utama.")
			return
		}
	}

	if _, err := tx.ExecContext(r.Context(), `UPDATE work_base_points SET
		name = $1, latitude = $2, longitude = $3, radius_meters = $4, is_primary = $5,
		is_active = $6, updated_by = $7, updated_at = NOW()
		WHERE id = $8 AND work_base_id = $9 AND deleted_at IS NULL`,
		in.Name, in.Latitude, in.Longitude, in.RadiusMeters, in.IsPrimary, in.IsActive,
		actorID(r), id, workBaseID); err != nil {
		h.fail(w, err, "Gagal menyimpan titik absen.")
		return
	}
	if err := h.ensurePrimaryPoint(r.Context(), tx, workBaseID); err != nil {
		h.fail(w, err, "Gagal mengatur titik utama.")
		return
	}
	if err := h.record(r, tx, "update", "work_base_point", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit titik absen.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan titik absen.")
		return
	}

	row, err := h.readPoint(r.Context(), workBaseID, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat titik absen.")
		return
	}
	httpx.Data(w, h.pointDTO(row))
}

func (h *handler) ensurePrimaryPoint(ctx context.Context, tx *sql.Tx, workBaseID int64) error {
	var primary int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM work_base_points
		 WHERE work_base_id = $1 AND is_primary = TRUE AND is_active = TRUE AND deleted_at IS NULL`,
		workBaseID).Scan(&primary); err != nil {
		return err
	}
	if primary > 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE work_base_points SET is_primary = TRUE
		WHERE id = (
			SELECT id FROM work_base_points
			WHERE work_base_id = $1 AND is_active = TRUE AND deleted_at IS NULL
			ORDER BY name, id LIMIT 1
		)`, workBaseID)
	return err
}

func (h *handler) deletePoint(w http.ResponseWriter, r *http.Request) {
	workBaseID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	id, ok := pathID(r, "pointId")
	if !ok {
		httpx.NotFound(w, "Titik absen tidak ditemukan.")
		return
	}
	existing, err := h.readPoint(r.Context(), workBaseID, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Titik absen tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat titik absen.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(r.Context(),
		`UPDATE work_base_points SET deleted_at = NOW(), is_active = FALSE, is_primary = FALSE,
		 updated_by = $1, updated_at = NOW() WHERE id = $2 AND work_base_id = $3`,
		actorID(r), id, workBaseID); err != nil {
		h.fail(w, err, "Gagal menghapus titik absen.")
		return
	}
	if err := h.ensurePrimaryPoint(r.Context(), tx, workBaseID); err != nil {
		h.fail(w, err, "Gagal mengatur titik utama.")
		return
	}
	if err := h.record(r, tx, "delete", "work_base_point", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit titik absen.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus titik absen.")
		return
	}
	httpx.OK(w, "Titik absen dihapus.")
}
