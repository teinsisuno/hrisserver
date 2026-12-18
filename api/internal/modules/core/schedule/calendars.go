package schedule

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/hris-majalengka/api/internal/httpx"
)

var calendarCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,29}$`)

type calendarRow struct {
	ID            int64
	UUID          string
	Code          string
	Name          string
	Year          int
	Description   sql.NullString
	WeekendDays   []int
	HalfDayDays   []int
	IsDefault     bool
	IsActive      bool
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
	HolidayCount  int
}

type calendarPayload struct {
	Code        *string `json:"code"`
	Name        *string `json:"name"`
	Year        *int    `json:"year"`
	Description *string `json:"description"`
	WeekendDays *[]int  `json:"weekend_days"`
	HalfDayDays *[]int  `json:"half_day_days"`
	IsDefault   *bool   `json:"is_default"`
	IsActive    *bool   `json:"is_active"`
}

type calendarInput struct {
	Code        string
	Name        string
	Year        int
	Description *string
	WeekendDays []int
	HalfDayDays []int
	IsDefault   bool
	IsActive    bool
}

const calendarSelect = `SELECT c.id, c.uuid, c.code, c.name, c.year, c.description,
		c.weekend_days, c.half_day_days, c.is_default, c.is_active, c.created_at, c.updated_at,
		c.updated_by, u.name,
		(SELECT COUNT(*) FROM holidays h
		 WHERE h.calendar_id = c.id AND h.deleted_at IS NULL) AS holiday_count
	FROM work_calendars c
	LEFT JOIN users u ON u.id = c.updated_by`

func (h *handler) readCalendar(ctx context.Context, id int64) (*calendarRow, error) {
	row := &calendarRow{}
	var weekend, halfDay []byte
	err := h.deps.DB.QueryRowContext(ctx, calendarSelect+` WHERE c.id = $1 AND c.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.UUID, &row.Code, &row.Name, &row.Year, &row.Description, &weekend,
			&halfDay, &row.IsDefault, &row.IsActive, &row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy,
			&row.UpdatedByName, &row.HolidayCount)
	if err != nil {
		return nil, err
	}
	row.WeekendDays = decodeDays(weekend, []int{7})
	row.HalfDayDays = decodeDays(halfDay, []int{})
	return row, nil
}

func decodeDays(raw []byte, fallback []int) []int {
	if len(raw) == 0 {
		return fallback
	}
	var days []int
	if err := json.Unmarshal(raw, &days); err != nil || days == nil {
		return fallback
	}
	return days
}

func (h *handler) calendarDTO(row *calendarRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":            row.ID,
		"uuid":          row.UUID,
		"code":          row.Code,
		"name":          row.Name,
		"year":          row.Year,
		"description":   nullString(row.Description),
		"weekend_days":  row.WeekendDays,
		"half_day_days": row.HalfDayDays,
		"is_default":    row.IsDefault,
		"is_active":     row.IsActive,
		"holiday_count": row.HolidayCount,
		"created_at":    nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":    nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":    updatedBy,
	}
}

func (h *handler) listCalendars(w http.ResponseWriter, r *http.Request) {
	page := readPagination(r)
	status, ok := statusClause("c", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if len([]rune(search)) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}

	where := `c.deleted_at IS NULL` + status
	args := []any{}
	if raw := strings.TrimSpace(r.URL.Query().Get("year")); raw != "" {
		year, err := strconv.Atoi(raw)
		if err != nil || year < 2000 || year > 2100 {
			httpx.FieldError(w, map[string]string{"year": "Tahun harus 2000–2100."})
			return
		}
		where += ` AND c.year = ` + argMark(&args, year)
	}
	if search != "" {
		mark := argMark(&args, likePattern(search))
		where += ` AND (c.code ILIKE ` + mark + ` OR c.name ILIKE ` + mark + `)`
	}

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM work_calendars c WHERE `+where, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung kalender.")
		return
	}

	limit := argMark(&args, page.PerPage)
	offset := argMark(&args, page.Offset)
	rows, err := h.deps.DB.QueryContext(r.Context(), calendarSelect+` WHERE `+where+
		` ORDER BY c.year DESC, c.is_default DESC, c.code, c.id LIMIT `+limit+` OFFSET `+offset,
		args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row := &calendarRow{}
		var weekend, halfDay []byte
		if err := rows.Scan(&row.ID, &row.UUID, &row.Code, &row.Name, &row.Year,
			&row.Description, &weekend, &halfDay, &row.IsDefault, &row.IsActive, &row.CreatedAt,
			&row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName, &row.HolidayCount); err != nil {
			h.fail(w, err, "Gagal membaca kalender.")
			return
		}
		row.WeekendDays = decodeDays(weekend, []int{7})
		row.HalfDayDays = decodeDays(halfDay, []int{})
		items = append(items, h.calendarDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca kalender.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

func (h *handler) getCalendar(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	row, err := h.readCalendar(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}
	httpx.Data(w, h.calendarDTO(row))
}

func normalizeWeekendDays(days []int) ([]int, string) {
	if len(days) > 7 {
		return nil, "Maksimal 7 hari."
	}
	seen := map[int]bool{}
	out := make([]int, 0, len(days))
	for _, day := range days {
		if day < 1 || day > 7 {
			return nil, "Hari harus 1 (Senin) sampai 7 (Minggu)."
		}
		if seen[day] {
			return nil, "Hari tidak boleh ganda."
		}
		seen[day] = true
		out = append(out, day)
	}
	sort.Ints(out)
	return out, ""
}

func (h *handler) validateCalendar(ctx context.Context, raw calendarPayload, existing *calendarRow, create bool) (calendarInput, map[string]string, error) {
	fields := map[string]string{}
	in := calendarInput{IsActive: true, WeekendDays: []int{7}, HalfDayDays: []int{}}
	if existing != nil {
		in = calendarInput{
			Code:        existing.Code,
			Name:        existing.Name,
			Year:        existing.Year,
			Description: nil,
			WeekendDays: existing.WeekendDays,
			HalfDayDays: existing.HalfDayDays,
			IsDefault:   existing.IsDefault,
			IsActive:    existing.IsActive,
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
	}

	if raw.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*raw.Code))
		switch {
		case !calendarCodePattern.MatchString(code):
			fields["code"] = "Kode 2–30 karakter: huruf besar, angka, garis bawah, tanda hubung."
		case existing != nil && code != existing.Code:
			fields["code"] = "Kode tidak dapat diubah."
		default:
			in.Code = code
		}
	} else if create {
		fields["code"] = "Kode wajib diisi."
	}

	if raw.Name != nil {
		name := strings.TrimSpace(*raw.Name)
		switch {
		case name == "":
			fields["name"] = "Nama kalender wajib diisi."
		case len([]rune(name)) > 255:
			fields["name"] = "Nama kalender maksimal 255 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama kalender wajib diisi."
	}

	if raw.Year != nil {
		if *raw.Year < 2000 || *raw.Year > 2100 {
			fields["year"] = "Tahun harus 2000–2100."
		} else if existing != nil && *raw.Year != existing.Year {
			fields["year"] = "Tahun tidak dapat diubah."
		} else {
			in.Year = *raw.Year
		}
	} else if create {
		fields["year"] = "Tahun wajib diisi."
	}

	if raw.Description != nil {
		value := strings.TrimSpace(*raw.Description)
		if value == "" {
			in.Description = nil
		} else if len([]rune(value)) > 2000 {
			fields["description"] = "Deskripsi maksimal 2000 karakter."
		} else {
			in.Description = &value
		}
	}

	if raw.WeekendDays != nil {
		days, message := normalizeWeekendDays(*raw.WeekendDays)
		if message != "" {
			fields["weekend_days"] = message
		} else {
			in.WeekendDays = days
		}
	}
	if raw.HalfDayDays != nil {
		days, message := normalizeWeekendDays(*raw.HalfDayDays)
		if message != "" {
			fields["half_day_days"] = message
		} else {
			in.HalfDayDays = days
		}
	}
	if _, exists := fields["weekend_days"]; !exists {
		if _, exists := fields["half_day_days"]; !exists {
			off := map[int]bool{}
			for _, day := range in.WeekendDays {
				off[day] = true
			}
			for _, day := range in.HalfDayDays {
				if off[day] {
					fields["half_day_days"] = "Hari tidak boleh sekaligus libur dan setengah hari."
					break
				}
			}
		}
	}
	if raw.IsDefault != nil {
		in.IsDefault = *raw.IsDefault
	}
	if raw.IsActive != nil {
		in.IsActive = *raw.IsActive
	}
	if !in.IsActive {
		in.IsDefault = false
	}

	if in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM work_calendars WHERE code = $1 AND deleted_at IS NULL`
		args := []any{in.Code}
		if existing != nil {
			query += ` AND id <> ` + argMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai kalender lain."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createCalendar(w http.ResponseWriter, r *http.Request) {
	var raw calendarPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateCalendar(r.Context(), raw, nil, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa kalender.")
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
		`SELECT COUNT(*) FROM work_calendars
		 WHERE year = $1 AND is_active = TRUE AND deleted_at IS NULL`, in.Year).Scan(&active); err != nil {
		h.fail(w, err, "Gagal memeriksa kalender aktif.")
		return
	}
	if active == 0 {
		in.IsDefault = true
	}
	if in.IsDefault {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_calendars SET is_default = FALSE
			 WHERE year = $1 AND is_default = TRUE AND deleted_at IS NULL`, in.Year); err != nil {
			h.fail(w, err, "Gagal mengatur kalender utama.")
			return
		}
	}

	weekend, _ := json.Marshal(in.WeekendDays)
	halfDay, _ := json.Marshal(in.HalfDayDays)
	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO work_calendars
		(uuid, code, name, year, description, weekend_days, half_day_days, is_default, is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5::jsonb, $6::jsonb, $7, $8, $9, $10) RETURNING id`,
		in.Code, in.Name, in.Year, in.Description, string(weekend), string(halfDay),
		in.IsDefault, in.IsActive, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan kalender.")
		return
	}
	if err := h.record(r, tx, "create", "work_calendar", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit kalender.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan kalender.")
		return
	}

	row, err := h.readCalendar(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}
	httpx.Created(w, h.calendarDTO(row))
}

func (h *handler) updateCalendar(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	existing, err := h.readCalendar(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}

	var raw calendarPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateCalendar(r.Context(), raw, existing, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa kalender.")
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

	if in.IsDefault {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_calendars SET is_default = FALSE
			 WHERE year = $1 AND id <> $2 AND is_default = TRUE AND deleted_at IS NULL`,
			existing.Year, id); err != nil {
			h.fail(w, err, "Gagal mengatur kalender utama.")
			return
		}
	}

	weekend, _ := json.Marshal(in.WeekendDays)
	halfDay, _ := json.Marshal(in.HalfDayDays)
	if _, err := tx.ExecContext(r.Context(), `UPDATE work_calendars SET
		name = $1, description = $2, weekend_days = $3::jsonb, half_day_days = $4::jsonb, is_default = $5, is_active = $6,
		updated_by = $7, updated_at = NOW()
		WHERE id = $8 AND deleted_at IS NULL`,
		in.Name, in.Description, string(weekend), string(halfDay), in.IsDefault, in.IsActive,
		actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan kalender.")
		return
	}
	if err := h.ensureDefault(r.Context(), tx, existing.Year); err != nil {
		h.fail(w, err, "Gagal mengatur kalender utama.")
		return
	}
	if err := h.record(r, tx, "update", "work_calendar", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit kalender.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan kalender.")
		return
	}

	row, err := h.readCalendar(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}
	httpx.Data(w, h.calendarDTO(row))
}

func (h *handler) ensureDefault(ctx context.Context, tx *sql.Tx, year int) error {
	var primary int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM work_calendars
		WHERE year = $1 AND is_default = TRUE AND is_active = TRUE AND deleted_at IS NULL`, year).Scan(&primary); err != nil {
		return err
	}
	if primary > 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE work_calendars SET is_default = TRUE
		WHERE id = (
			SELECT id FROM work_calendars
			WHERE year = $1 AND is_active = TRUE AND deleted_at IS NULL
			ORDER BY code, id LIMIT 1
		)`, year)
	return err
}

func (h *handler) deleteCalendar(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	existing, err := h.readCalendar(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Kalender tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat kalender.")
		return
	}
	if existing.HolidayCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Kalender masih punya hari libur. Hapus hari libur terlebih dahulu.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE work_calendars SET deleted_at = NOW(), is_active = FALSE, is_default = FALSE,
		 updated_by = $1, updated_at = NOW() WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus kalender.")
		return
	}
	if err := h.ensureDefault(r.Context(), tx, existing.Year); err != nil {
		h.fail(w, err, "Gagal mengatur kalender utama.")
		return
	}
	if err := h.record(r, tx, "delete", "work_calendar", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit kalender.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus kalender.")
		return
	}
	httpx.OK(w, "Kalender dihapus.")
}
