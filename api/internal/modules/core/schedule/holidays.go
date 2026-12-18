package schedule

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/httpx"
)

var errHolidayDuplicate = errors.New("hari libur ganda")

var holidayTypes = map[string]bool{
	"nasional": true, "cuti_bersama": true, "perusahaan": true, "lainnya": true,
}

type holidayRow struct {
	ID            int64
	UUID          string
	CalendarID    int64
	Date          time.Time
	Name          string
	Description   sql.NullString
	Type          string
	IsNational    bool
	IsCompany     bool
	IsActive      bool
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
}

type holidayPayload struct {
	Date        *string `json:"date"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Type        *string `json:"type"`
	IsNational  *bool   `json:"is_national_holiday"`
	IsCompany   *bool   `json:"is_company_holiday"`
	IsActive    *bool   `json:"is_active"`
}

type holidayInput struct {
	Date        time.Time
	Name        string
	Description *string
	Type        string
	IsNational  bool
	IsCompany   bool
	IsActive    bool
}

const holidaySelect = `SELECT h.id, h.uuid, h.calendar_id, h.date, h.name, h.description,
		h.type, h.is_national_holiday, h.is_company_holiday, h.is_active,
		h.created_at, h.updated_at, h.updated_by, u.name
	FROM holidays h
	LEFT JOIN users u ON u.id = h.updated_by`

func (h *handler) readHoliday(ctx context.Context, calendarID, id int64) (*holidayRow, error) {
	row := &holidayRow{}
	err := h.deps.DB.QueryRowContext(ctx, holidaySelect+
		` WHERE h.id = $1 AND h.calendar_id = $2 AND h.deleted_at IS NULL`, id, calendarID).
		Scan(&row.ID, &row.UUID, &row.CalendarID, &row.Date, &row.Name, &row.Description,
			&row.Type, &row.IsNational, &row.IsCompany, &row.IsActive, &row.CreatedAt,
			&row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) holidayDTO(row *holidayRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":                  row.ID,
		"uuid":                row.UUID,
		"calendar_id":         row.CalendarID,
		"date":                row.Date.Format("2006-01-02"),
		"name":                row.Name,
		"description":         nullString(row.Description),
		"type":                row.Type,
		"is_national_holiday": row.IsNational,
		"is_company_holiday":  row.IsCompany,
		"is_active":           row.IsActive,
		"created_at":          nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":          nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":          updatedBy,
	}
}

func (h *handler) calendarOrFail(w http.ResponseWriter, r *http.Request) (*calendarRow, bool) {
	calendarID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return nil, false
	}
	row, err := h.readCalendar(r.Context(), calendarID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return nil, false
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return nil, false
	}
	return row, true
}

func (h *handler) listHolidays(w http.ResponseWriter, r *http.Request) {
	calendar, ok := h.calendarOrFail(w, r)
	if !ok {
		return
	}
	status, ok := statusClause("h", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if len([]rune(search)) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}

	where := `h.calendar_id = $1 AND h.deleted_at IS NULL` + status
	args := []any{calendar.ID}
	if search != "" {
		mark := argMark(&args, likePattern(search))
		where += ` AND (h.name ILIKE ` + mark + ` OR h.description ILIKE ` + mark + `)`
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), holidaySelect+` WHERE `+where+
		` ORDER BY h.date, h.name, h.id`, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat hari libur.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 24)
	for rows.Next() {
		row := &holidayRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.CalendarID, &row.Date, &row.Name,
			&row.Description, &row.Type, &row.IsNational, &row.IsCompany, &row.IsActive,
			&row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName); err != nil {
			h.fail(w, err, "Gagal membaca hari libur.")
			return
		}
		items = append(items, h.holidayDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca hari libur.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) validateHoliday(ctx context.Context, raw holidayPayload, calendar *calendarRow, existing *holidayRow, create bool) (holidayInput, map[string]string, error) {
	fields := map[string]string{}
	in := holidayInput{Type: "nasional", IsActive: true}
	if existing != nil {
		in = holidayInput{
			Date:       existing.Date,
			Name:       existing.Name,
			Type:       existing.Type,
			IsNational: existing.IsNational,
			IsCompany:  existing.IsCompany,
			IsActive:   existing.IsActive,
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
	}

	if raw.Date != nil {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw.Date))
		if err != nil {
			fields["date"] = "Tanggal harus berformat YYYY-MM-DD."
		} else {
			in.Date = parsed
		}
	} else if create {
		fields["date"] = "Tanggal wajib diisi."
	}

	if raw.Name != nil {
		name := strings.TrimSpace(*raw.Name)
		switch {
		case name == "":
			fields["name"] = "Nama hari libur wajib diisi."
		case len([]rune(name)) > 255:
			fields["name"] = "Nama hari libur maksimal 255 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama hari libur wajib diisi."
	}

	if raw.Description != nil {
		value := strings.TrimSpace(*raw.Description)
		if value == "" {
			in.Description = nil
		} else if len([]rune(value)) > 255 {
			fields["description"] = "Deskripsi maksimal 255 karakter."
		} else {
			in.Description = &value
		}
	}

	if raw.Type != nil {
		kind := strings.ToLower(strings.TrimSpace(*raw.Type))
		if !holidayTypes[kind] {
			fields["type"] = "Jenis harus nasional, cuti_bersama, perusahaan, atau lainnya."
		} else {
			in.Type = kind
		}
	}
	if raw.IsNational != nil {
		in.IsNational = *raw.IsNational
	}
	if raw.IsCompany != nil {
		in.IsCompany = *raw.IsCompany
	}
	if raw.IsActive != nil {
		in.IsActive = *raw.IsActive
	}

	if in.Name != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM holidays
			WHERE calendar_id = $1 AND date = $2 AND name = $3 AND deleted_at IS NULL`
		args := []any{calendar.ID, in.Date.Format("2006-01-02"), in.Name}
		if existing != nil {
			query += ` AND id <> ` + argMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			return in, nil, errHolidayDuplicate
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createHoliday(w http.ResponseWriter, r *http.Request) {
	calendar, ok := h.calendarOrFail(w, r)
	if !ok {
		return
	}
	var raw holidayPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateHoliday(r.Context(), raw, calendar, nil, true)
	if errors.Is(err, errHolidayDuplicate) {
		httpx.Error(w, http.StatusConflict, "duplicate_holiday",
			"Hari libur dengan tanggal dan nama itu sudah ada.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memeriksa hari libur.")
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

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO holidays
		(uuid, calendar_id, date, name, description, type,
		 is_national_holiday, is_company_holiday, is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		calendar.ID, in.Date.Format("2006-01-02"), in.Name, in.Description, in.Type,
		in.IsNational, in.IsCompany, in.IsActive, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan hari libur.")
		return
	}
	if err := h.record(r, tx, "create", "holiday", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit hari libur.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan hari libur.")
		return
	}

	row, err := h.readHoliday(r.Context(), calendar.ID, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat hari libur.")
		return
	}
	httpx.Created(w, h.holidayDTO(row))
}

func (h *handler) updateHoliday(w http.ResponseWriter, r *http.Request) {
	calendar, ok := h.calendarOrFail(w, r)
	if !ok {
		return
	}
	id, ok := pathID(r, "holidayId")
	if !ok {
		httpx.NotFound(w, "Hari libur tidak ditemukan.")
		return
	}
	existing, err := h.readHoliday(r.Context(), calendar.ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Hari libur tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat hari libur.")
		return
	}

	var raw holidayPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateHoliday(r.Context(), raw, calendar, existing, false)
	if errors.Is(err, errHolidayDuplicate) {
		httpx.Error(w, http.StatusConflict, "duplicate_holiday",
			"Hari libur dengan tanggal dan nama itu sudah ada.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memeriksa hari libur.")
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
	if _, err := tx.ExecContext(r.Context(), `UPDATE holidays SET
		date = $1, name = $2, description = $3, type = $4, is_national_holiday = $5,
		is_company_holiday = $6, is_active = $7, updated_by = $8, updated_at = NOW()
		WHERE id = $9 AND calendar_id = $10 AND deleted_at IS NULL`,
		in.Date.Format("2006-01-02"), in.Name, in.Description, in.Type, in.IsNational,
		in.IsCompany, in.IsActive, actorID(r), id, calendar.ID); err != nil {
		h.fail(w, err, "Gagal menyimpan hari libur.")
		return
	}
	if err := h.record(r, tx, "update", "holiday", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit hari libur.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan hari libur.")
		return
	}

	row, err := h.readHoliday(r.Context(), calendar.ID, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat hari libur.")
		return
	}
	httpx.Data(w, h.holidayDTO(row))
}

func (h *handler) deleteHoliday(w http.ResponseWriter, r *http.Request) {
	calendar, ok := h.calendarOrFail(w, r)
	if !ok {
		return
	}
	id, ok := pathID(r, "holidayId")
	if !ok {
		httpx.NotFound(w, "Hari libur tidak ditemukan.")
		return
	}
	existing, err := h.readHoliday(r.Context(), calendar.ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Hari libur tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat hari libur.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE holidays SET deleted_at = NOW(), is_active = FALSE, updated_by = $1, updated_at = NOW()
		 WHERE id = $2 AND calendar_id = $3`, actorID(r), id, calendar.ID); err != nil {
		h.fail(w, err, "Gagal menghapus hari libur.")
		return
	}
	if err := h.record(r, tx, "delete", "holiday", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit hari libur.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus hari libur.")
		return
	}
	httpx.OK(w, "Hari libur dihapus.")
}
