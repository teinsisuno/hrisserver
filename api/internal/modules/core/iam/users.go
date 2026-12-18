package iam

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/httpx"
)

type roleRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type workBaseRef struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type userPayload struct {
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	Password           string  `json:"password"`
	Phone              *string `json:"phone"`
	EmployeeID         *int64  `json:"employee_id"`
	IsActive           *bool   `json:"is_active"`
	MustChangePassword *bool   `json:"must_change_password"`
	WorkBaseScopeAll   *bool   `json:"work_base_scope_all"`
	RoleIDs            []int64 `json:"role_ids"`
	WorkBaseIDs        []int64 `json:"work_base_ids"`
}

type userInput struct {
	Name               string
	Email              string
	Password           string
	Phone              *string
	EmployeeID         *int64
	IsActive           bool
	MustChangePassword bool
	WorkBaseScopeAll   bool
	RoleIDs            []int64
	WorkBaseIDs        []int64
}

type userRow struct {
	ID                 int64
	Name               string
	Email              string
	Phone              sql.NullString
	EmployeeID         sql.NullInt64
	IsActive           bool
	MustChangePassword bool
	WorkBaseScopeAll   bool
	LastLoginAt        sql.NullTime
	CreatedAt          sql.NullTime
}

const userColumns = `u.id, u.name, u.email, u.phone, u.employee_id, u.is_active,
	u.must_change_password, u.work_base_scope_all,
	u.last_login_at, u.created_at`

func scanUser(scanner interface{ Scan(...any) error }) (userRow, error) {
	var u userRow
	err := scanner.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.EmployeeID, &u.IsActive,
		&u.MustChangePassword, &u.WorkBaseScopeAll, &u.LastLoginAt, &u.CreatedAt)
	return u, err
}

func (u userRow) json(loc *time.Location, roles []roleRef, bases []workBaseRef) httpx.H {
	roleIDs := make([]int64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	workBaseIDs := make([]int64, 0, len(bases))
	for _, base := range bases {
		workBaseIDs = append(workBaseIDs, base.ID)
	}
	if roles == nil {
		roles = []roleRef{}
	}
	if bases == nil {
		bases = []workBaseRef{}
	}

	var phone, employeeID, lastLogin, createdAt any
	if u.Phone.Valid {
		phone = u.Phone.String
	}
	if u.EmployeeID.Valid {
		employeeID = u.EmployeeID.Int64
	}
	if u.LastLoginAt.Valid {
		lastLogin = u.LastLoginAt.Time.In(loc).Format("2006-01-02 15:04")
	}
	if u.CreatedAt.Valid {
		createdAt = u.CreatedAt.Time.In(loc).Format("2006-01-02 15:04")
	}

	return httpx.H{
		"id":                   u.ID,
		"name":                 u.Name,
		"email":                u.Email,
		"phone":                phone,
		"employee_id":          employeeID,
		"is_active":            u.IsActive,
		"must_change_password": u.MustChangePassword,
		"work_base_scope_all":  u.WorkBaseScopeAll,
		"last_login_at":        lastLogin,
		"created_at":           createdAt,
		"roles":                roles,
		"role_ids":             roleIDs,
		"work_bases":           bases,
		"work_base_ids":        workBaseIDs,
	}
}

/* --------------------------------------------------------------- daftar - */

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := readPagination(r)

	where := []string{"u.deleted_at IS NULL"}
	args := []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		n := len(args) + 1
		where = append(where, fmt.Sprintf("(u.name ILIKE $%d OR u.email ILIKE $%d)", n, n+1))
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	switch r.URL.Query().Get("status") {
	case "active":
		where = append(where, "u.is_active = TRUE")
	case "inactive":
		where = append(where, "u.is_active = FALSE")
	}
	if role := strings.TrimSpace(r.URL.Query().Get("role")); role != "" {
		n := len(args) + 1
		where = append(where,
			fmt.Sprintf("EXISTS (SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = u.id AND r.code = $%d)", n))
		args = append(args, role)
	}
	clause := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := h.deps.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM users u"+clause, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung pengguna.")
		return
	}

	limitPos := len(args) + 1
	query := fmt.Sprintf("SELECT %s FROM users u%s ORDER BY u.name ASC, u.id ASC LIMIT $%d OFFSET $%d",
		userColumns, clause, limitPos, limitPos+1)
	rows, err := h.deps.DB.QueryContext(ctx, query, append(append([]any{}, args...), page.PerPage, page.Offset)...)
	if err != nil {
		h.fail(w, err, "Gagal membaca daftar pengguna.")
		return
	}
	defer rows.Close()

	items := make([]userRow, 0, page.PerPage)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca daftar pengguna.")
			return
		}
		items = append(items, user)
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca daftar pengguna.")
		return
	}

	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	roles, err := h.rolesFor(ctx, ids)
	if err != nil {
		h.fail(w, err, "Gagal membaca role pengguna.")
		return
	}
	bases, err := h.workBasesFor(ctx, ids)
	if err != nil {
		h.fail(w, err, "Gagal membaca work base pengguna.")
		return
	}

	out := make([]httpx.H, 0, len(items))
	for _, item := range items {
		out = append(out, item.json(h.deps.Cfg.Location(), roles[item.ID], bases[item.ID]))
	}
	httpx.Page(w, out, page.meta(total))
}

func (h *handler) rolesFor(ctx context.Context, userIDs []int64) (map[int64][]roleRef, error) {
	out := map[int64][]roleRef{}
	marks, args := placeholders(userIDs)
	if marks == "" {
		return out, nil
	}
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT ur.user_id, r.id, r.code, r.name
		FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id IN (`+marks+`) ORDER BY r.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID int64
		var role roleRef
		if err := rows.Scan(&userID, &role.ID, &role.Code, &role.Name); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], role)
	}
	return out, rows.Err()
}

func (h *handler) workBasesFor(ctx context.Context, userIDs []int64) (map[int64][]workBaseRef, error) {
	out := map[int64][]workBaseRef{}
	marks, args := placeholders(userIDs)
	if marks == "" {
		return out, nil
	}
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT uwb.user_id, w.id, w.code, w.name
		FROM user_work_bases uwb JOIN work_bases w ON w.id = uwb.work_base_id
		WHERE uwb.user_id IN (`+marks+`) ORDER BY w.sort_order, w.name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID int64
		var base workBaseRef
		if err := rows.Scan(&userID, &base.ID, &base.Code, &base.Name); err != nil {
			return nil, err
		}
		out[userID] = append(out[userID], base)
	}
	return out, rows.Err()
}

/* --------------------------------------------------------------- detail - */

func (h *handler) detail(ctx context.Context, id int64) (httpx.H, error) {
	row := h.deps.DB.QueryRowContext(ctx, "SELECT "+userColumns+
		" FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL", id)
	user, err := scanUser(row)
	if err == sql.ErrNoRows {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}

	ids := []int64{id}
	roles, err := h.rolesFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	bases, err := h.workBasesFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	return user.json(h.deps.Cfg.Location(), roles[id], bases[id]), nil
}

func (h *handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	payload, err := h.detail(r.Context(), id)
	if err == errNotFound {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca pengguna.")
		return
	}
	httpx.Data(w, payload)
}

// loadPayload mengambil keadaan pengguna sekarang untuk penggabungan PUT.
func (h *handler) loadPayload(ctx context.Context, id int64) (*userPayload, error) {
	row := h.deps.DB.QueryRowContext(ctx, `SELECT u.name, u.email, u.phone, u.employee_id,
		u.is_active, u.must_change_password, u.work_base_scope_all
		FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL`, id)

	var (
		name, email                  string
		phone                        sql.NullString
		employeeID                   sql.NullInt64
		active, mustChange, scopeAll bool
	)
	if err := row.Scan(&name, &email, &phone, &employeeID, &active, &mustChange, &scopeAll); err != nil {
		if err == sql.ErrNoRows {
			return nil, errNotFound
		}
		return nil, err
	}

	roles, err := h.rolesFor(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	bases, err := h.workBasesFor(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	roleIDs := make([]int64, 0, len(roles[id]))
	for _, role := range roles[id] {
		roleIDs = append(roleIDs, role.ID)
	}
	baseIDs := make([]int64, 0, len(bases[id]))
	for _, base := range bases[id] {
		baseIDs = append(baseIDs, base.ID)
	}

	payload := &userPayload{
		Name:               name,
		Email:              email,
		IsActive:           &active,
		MustChangePassword: &mustChange,
		WorkBaseScopeAll:   &scopeAll,
		RoleIDs:            roleIDs,
		WorkBaseIDs:        baseIDs,
	}
	if phone.Valid {
		value := phone.String
		payload.Phone = &value
	}
	if employeeID.Valid {
		value := employeeID.Int64
		payload.EmployeeID = &value
	}
	return payload, nil
}

/* ----------------------------------------------------------- validasi --- */

func (h *handler) validateUser(ctx context.Context, raw userPayload, id int64, isCreate bool) (*userInput, map[string]string, error) {
	fields := map[string]string{}
	in := &userInput{}

	in.Name = strings.TrimSpace(raw.Name)
	switch {
	case in.Name == "":
		fields["name"] = "Nama wajib diisi."
	case utf8.RuneCountInString(in.Name) > 255:
		fields["name"] = "Nama maksimal 255 karakter."
	}

	in.Email = strings.ToLower(strings.TrimSpace(raw.Email))
	switch {
	case in.Email == "":
		fields["email"] = "Email wajib diisi."
	case !strings.Contains(in.Email, "@") || strings.HasPrefix(in.Email, "@") || len(in.Email) > 255:
		fields["email"] = "Format email tidak valid."
	default:
		var used int
		err := h.deps.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM users WHERE email = $1 AND deleted_at IS NULL AND id <> $2`,
			in.Email, id).Scan(&used)
		if err != nil {
			return nil, nil, err
		}
		if used > 0 {
			fields["email"] = "Email sudah dipakai akun lain."
		}
	}

	in.Password = raw.Password
	if isCreate || in.Password != "" {
		if utf8.RuneCountInString(in.Password) < 8 {
			fields["password"] = "Kata sandi minimal 8 karakter."
		}
	}

	if raw.Phone != nil {
		phone := strings.TrimSpace(*raw.Phone)
		if phone != "" {
			if len(phone) > 50 {
				fields["phone"] = "Nomor telepon maksimal 50 karakter."
			}
			in.Phone = &phone
		}
	}
	in.EmployeeID = raw.EmployeeID

	in.IsActive = raw.IsActive == nil || *raw.IsActive
	in.MustChangePassword = raw.MustChangePassword != nil && *raw.MustChangePassword
	in.WorkBaseScopeAll = raw.WorkBaseScopeAll != nil && *raw.WorkBaseScopeAll

	in.RoleIDs = uniqueIDs(raw.RoleIDs)
	if len(in.RoleIDs) > 0 {
		found, err := h.countExisting(ctx, "SELECT COUNT(*) FROM roles WHERE id", in.RoleIDs)
		if err != nil {
			return nil, nil, err
		}
		if found != len(in.RoleIDs) {
			fields["role_ids"] = "Ada role yang tidak dikenal."
		}
	}

	in.WorkBaseIDs = uniqueIDs(raw.WorkBaseIDs)
	if in.WorkBaseScopeAll {
		// "Semua work base" tidak butuh penugasan; baris lama dibersihkan.
		in.WorkBaseIDs = nil
	} else {
		if len(in.WorkBaseIDs) == 0 {
			fields["work_base_ids"] = "Pilih minimal satu work base, atau centang \"semua work base\"."
		} else {
			found, err := h.countExisting(ctx,
				"SELECT COUNT(*) FROM work_bases WHERE deleted_at IS NULL AND id", in.WorkBaseIDs)
			if err != nil {
				return nil, nil, err
			}
			if found != len(in.WorkBaseIDs) {
				fields["work_base_ids"] = "Ada work base yang tidak dikenal."
			}
		}
	}

	return in, fields, nil
}

/* ---------------------------------------------------------------- tulis - */

func replaceUserRoles(ctx context.Context, tx *sql.Tx, userID int64, roleIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, userID, roleID); err != nil {
			return err
		}
	}
	return nil
}

func replaceUserWorkBases(ctx context.Context, tx *sql.Tx, userID int64, baseIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_work_bases WHERE user_id = $1`, userID); err != nil {
		return err
	}
	for _, baseID := range baseIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_work_bases (user_id, work_base_id) VALUES ($1, $2)`, userID, baseID); err != nil {
			return err
		}
	}
	return nil
}

func (h *handler) createUser(w http.ResponseWriter, r *http.Request) {
	var raw userPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateUser(r.Context(), raw, 0, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa data pengguna.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		h.fail(w, err, "Gagal menyiapkan kata sandi.")
		return
	}

	ctx := r.Context()
	tx, err := h.tx(ctx)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer tx.Rollback()

	var newID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO users
		(name, email, password_hash, phone, employee_id, is_active,
		 must_change_password, work_base_scope_all, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),NOW()) RETURNING id`,
		in.Name, in.Email, hash, in.Phone, in.EmployeeID, in.IsActive,
		in.MustChangePassword, in.WorkBaseScopeAll).Scan(&newID)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan pengguna.")
		return
	}
	if err := replaceUserRoles(ctx, tx, newID, in.RoleIDs); err != nil {
		h.fail(w, err, "Gagal menyimpan role pengguna.")
		return
	}
	if err := replaceUserWorkBases(ctx, tx, newID, in.WorkBaseIDs); err != nil {
		h.fail(w, err, "Gagal menyimpan work base pengguna.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan pengguna.")
		return
	}

	payload, err := h.detail(ctx, newID)
	if err != nil {
		h.fail(w, err, "Pengguna tersimpan, tetapi gagal dibaca ulang.")
		return
	}
	httpx.Created(w, payload)
}

func (h *handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	var raw userPayload
	if !decode(w, r, &raw) {
		return
	}

	ctx := r.Context()
	current, err := h.loadPayload(ctx, id)
	if err == errNotFound {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca pengguna.")
		return
	}

	merged := *current
	merged.Password = raw.Password
	if raw.Name != "" {
		merged.Name = raw.Name
	}
	if raw.Email != "" {
		merged.Email = raw.Email
	}
	if raw.Phone != nil {
		merged.Phone = raw.Phone
	}
	if raw.EmployeeID != nil {
		merged.EmployeeID = raw.EmployeeID
	}
	if raw.IsActive != nil {
		merged.IsActive = raw.IsActive
	}
	if raw.MustChangePassword != nil {
		merged.MustChangePassword = raw.MustChangePassword
	}
	if raw.WorkBaseScopeAll != nil {
		merged.WorkBaseScopeAll = raw.WorkBaseScopeAll
	}
	if raw.RoleIDs != nil {
		merged.RoleIDs = raw.RoleIDs
	}
	if raw.WorkBaseIDs != nil {
		merged.WorkBaseIDs = raw.WorkBaseIDs
	}

	principal := auth.PrincipalFrom(ctx)
	if principal != nil && principal.User.ID == id {
		if raw.IsActive != nil && !*raw.IsActive {
			httpx.FieldError(w, map[string]string{"is_active": "Tidak dapat menonaktifkan akun sendiri."})
			return
		}
		if raw.RoleIDs != nil {
			httpx.Error(w, http.StatusConflict, "self_role_change",
				"Role akun sendiri tidak dapat diubah. Minta akun superadmin lain.")
			return
		}
	}

	in, fields, err := h.validateUser(ctx, merged, id, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa data pengguna.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	tx, err := h.tx(ctx)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer tx.Rollback()

	if err := h.assertSuperadminRemains(ctx, tx, id, in.RoleIDs, in.IsActive); err != nil {
		if err == errLastSuperadmin {
			httpx.Error(w, http.StatusConflict, "last_superadmin",
				"Harus ada setidaknya satu superadmin aktif.")
			return
		}
		h.fail(w, err, "Gagal memeriksa superadmin.")
		return
	}

	if _, err := tx.ExecContext(ctx, `UPDATE users SET name = $1, email = $2, phone = $3,
			employee_id = $4, is_active = $5, must_change_password = $6, work_base_scope_all = $7,
			updated_at = NOW()
		WHERE id = $8 AND deleted_at IS NULL`,
		in.Name, in.Email, in.Phone, in.EmployeeID, in.IsActive,
		in.MustChangePassword, in.WorkBaseScopeAll, id); err != nil {
		h.fail(w, err, "Gagal menyimpan pengguna.")
		return
	}

	if in.Password != "" {
		hash, err := auth.HashPassword(in.Password)
		if err != nil {
			h.fail(w, err, "Gagal menyiapkan kata sandi.")
			return
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE users SET password_hash = $1, must_change_password = FALSE, updated_at = NOW() WHERE id = $2`,
			hash, id); err != nil {
			h.fail(w, err, "Gagal menyimpan kata sandi.")
			return
		}
	}

	if err := replaceUserRoles(ctx, tx, id, in.RoleIDs); err != nil {
		h.fail(w, err, "Gagal menyimpan role pengguna.")
		return
	}
	if err := replaceUserWorkBases(ctx, tx, id, in.WorkBaseIDs); err != nil {
		h.fail(w, err, "Gagal menyimpan work base pengguna.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan pengguna.")
		return
	}

	payload, err := h.detail(ctx, id)
	if err != nil {
		h.fail(w, err, "Pengguna tersimpan, tetapi gagal dibaca ulang.")
		return
	}
	httpx.Data(w, payload)
}

// assertSuperadminRemains menolak perubahan yang menghapus superadmin aktif terakhir.
func (h *handler) assertSuperadminRemains(ctx context.Context, tx *sql.Tx, userID int64, roleIDs []int64, active bool) error {
	currentlySuper, err := h.hasSuperadminRole(ctx, userID)
	if err != nil {
		return err
	}
	if !currentlySuper {
		return nil
	}
	willBeSuper := false
	for _, roleID := range roleIDs {
		var code string
		if err := tx.QueryRowContext(ctx, `SELECT code FROM roles WHERE id = $1`, roleID).Scan(&code); err == nil && code == "superadmin" {
			willBeSuper = true
			break
		}
	}
	if willBeSuper && active {
		return nil
	}

	var others int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT u.id) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'superadmin' AND u.is_active = TRUE AND u.deleted_at IS NULL AND u.id <> $1`,
		userID).Scan(&others); err != nil {
		return err
	}
	if others == 0 {
		return errLastSuperadmin
	}
	return nil
}

func (h *handler) hasSuperadminRole(ctx context.Context, userID int64) (bool, error) {
	var total int
	err := h.deps.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND r.code = 'superadmin'`, userID).Scan(&total)
	return total > 0, err
}

func (h *handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	ctx := r.Context()
	principal := auth.PrincipalFrom(ctx)
	if principal != nil && principal.User.ID == id {
		httpx.Error(w, http.StatusConflict, "self_delete",
			"Akun sendiri tidak dapat dihapus.")
		return
	}

	super, err := h.hasSuperadminRole(ctx, id)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa role pengguna.")
		return
	}
	if super {
		var others int
		if err := h.deps.DB.QueryRowContext(ctx, `SELECT COUNT(DISTINCT u.id) FROM users u
			JOIN user_roles ur ON ur.user_id = u.id
			JOIN roles r ON r.id = ur.role_id
			WHERE r.code = 'superadmin' AND u.is_active = TRUE AND u.deleted_at IS NULL AND u.id <> $1`,
			id).Scan(&others); err != nil {
			h.fail(w, err, "Gagal memeriksa superadmin.")
			return
		}
		if others == 0 {
			httpx.Error(w, http.StatusConflict, "last_superadmin",
				"Harus ada setidaknya satu superadmin aktif.")
			return
		}
	}

	// Email asli dipindah ke deleted_from_email supaya indeks unik `email` bebas
	// dipakai akun baru (lihat 0070_users_email_tombstone.sql).
	result, err := h.deps.DB.ExecContext(ctx, `UPDATE users SET deleted_at = NOW(), is_active = FALSE,
		deleted_from_email = email,
		email = CONCAT('dihapus+', id, '+', LEFT(email, 180)),
		updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		h.fail(w, err, "Gagal menghapus pengguna.")
		return
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	httpx.OK(w, "Pengguna dihapus.")
}

func (h *handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	var payload struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &payload) {
		return
	}
	if utf8.RuneCountInString(payload.Password) < 8 {
		httpx.FieldError(w, map[string]string{"password": "Kata sandi minimal 8 karakter."})
		return
	}

	hash, err := auth.HashPassword(payload.Password)
	if err != nil {
		h.fail(w, err, "Gagal menyiapkan kata sandi.")
		return
	}
	result, err := h.deps.DB.ExecContext(r.Context(), `UPDATE users SET password_hash = $1,
		must_change_password = FALSE, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, hash, id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan kata sandi.")
		return
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		httpx.NotFound(w, "Pengguna tidak ditemukan.")
		return
	}
	httpx.OK(w, "Kata sandi diperbarui.")
}
