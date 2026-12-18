package iam

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{1,49}$`)

type roleRow struct {
	ID              int64
	Code            string
	Name            string
	Engines         []string
	IsSystem        bool
	AllPermissions  bool
	UserCount       int
	PermissionCount int
}

func (r roleRow) json() httpx.H {
	engines := r.Engines
	if engines == nil {
		engines = []string{}
	}
	return httpx.H{
		"id":               r.ID,
		"code":             r.Code,
		"name":             r.Name,
		"engine_access":    engines,
		"is_system":        r.IsSystem,
		"all_permissions":  r.AllPermissions,
		"user_count":       r.UserCount,
		"permission_count": r.PermissionCount,
	}
}

type matrixItem struct {
	Resource string `json:"resource"`
	V        bool   `json:"v"`
	C        bool   `json:"c"`
	U        bool   `json:"u"`
	D        bool   `json:"d"`
}

func (h *handler) listRoles(w http.ResponseWriter, r *http.Request) {
	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT r.id, r.code, r.name, r.engine_access,
			r.is_system, r.all_permissions,
			(SELECT COUNT(*) FROM user_roles ur
			  JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
			  WHERE ur.role_id = r.id) AS user_count,
			(SELECT COUNT(*) FROM role_permissions rp WHERE rp.role_id = r.id) AS permission_count
		FROM roles r ORDER BY r.id`)
	if err != nil {
		h.fail(w, err, "Gagal membaca daftar role.")
		return
	}
	defer rows.Close()

	out := make([]httpx.H, 0, 8)
	for rows.Next() {
		var role roleRow
		var engines []byte
		if err := rows.Scan(&role.ID, &role.Code, &role.Name, &engines, &role.IsSystem,
			&role.AllPermissions, &role.UserCount, &role.PermissionCount); err != nil {
			h.fail(w, err, "Gagal membaca daftar role.")
			return
		}
		_ = json.Unmarshal(engines, &role.Engines)
		out = append(out, role.json())
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca daftar role.")
		return
	}
	httpx.Data(w, out)
}

func (h *handler) roleRow(ctx context.Context, id int64) (roleRow, error) {
	var role roleRow
	var engines []byte
	err := h.deps.DB.QueryRowContext(ctx, `SELECT r.id, r.code, r.name, r.engine_access,
			r.is_system, r.all_permissions,
			(SELECT COUNT(*) FROM user_roles ur
			  JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
			  WHERE ur.role_id = r.id),
			(SELECT COUNT(*) FROM role_permissions rp WHERE rp.role_id = r.id)
		FROM roles r WHERE r.id = $1`, id).
		Scan(&role.ID, &role.Code, &role.Name, &engines, &role.IsSystem,
			&role.AllPermissions, &role.UserCount, &role.PermissionCount)
	if err == sql.ErrNoRows {
		return role, errNotFound
	}
	if err != nil {
		return role, err
	}
	_ = json.Unmarshal(engines, &role.Engines)
	return role, nil
}

func (h *handler) getRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	role, err := h.roleRow(r.Context(), id)
	if err == errNotFound {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca role.")
		return
	}
	items, err := h.matrixItems(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal membaca matriks izin.")
		return
	}
	payload := role.json()
	payload["permissions"] = items
	httpx.Data(w, payload)
}

type rolePayload struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Engines        []string `json:"engine_access"`
	AllPermissions *bool    `json:"all_permissions"`
}

var validEngines = map[string]bool{"core": true, "supervisor": true}

func normalizeEngines(raw []string) ([]string, bool) {
	seen := map[string]bool{}
	out := make([]string, 0, 2)
	for _, name := range raw {
		name = strings.ToLower(strings.TrimSpace(name))
		if !validEngines[name] {
			return nil, false
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out, len(out) > 0
}

func (h *handler) createRole(w http.ResponseWriter, r *http.Request) {
	var raw rolePayload
	if !decode(w, r, &raw) {
		return
	}
	fields := map[string]string{}

	code := strings.ToLower(strings.TrimSpace(raw.Code))
	if !roleCodePattern.MatchString(code) {
		fields["code"] = "Kode role: huruf kecil, angka, titik, atau garis bawah (2–50 karakter), diawali huruf."
	}
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		fields["name"] = "Nama role wajib diisi."
	} else if utf8.RuneCountInString(name) > 100 {
		fields["name"] = "Nama role maksimal 100 karakter."
	}
	engines, ok := normalizeEngines(raw.Engines)
	if !ok {
		fields["engine_access"] = "Pilih minimal satu engine: core atau supervisor."
	}

	if len(fields) == 0 {
		var used int
		if err := h.deps.DB.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM roles WHERE code = $1`, code).Scan(&used); err != nil {
			h.fail(w, err, "Gagal memeriksa kode role.")
			return
		}
		if used > 0 {
			fields["code"] = "Kode role sudah dipakai."
		}
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	enginesJSON, _ := json.Marshal(engines)
	all := raw.AllPermissions != nil && *raw.AllPermissions
	var id int64
	err := h.deps.DB.QueryRowContext(r.Context(), `INSERT INTO roles
		(code, name, engine_access, is_system, all_permissions, created_at, updated_at)
		VALUES ($1,$2,$3::jsonb,FALSE,$4,NOW(),NOW()) RETURNING id`,
		code, name, string(enginesJSON), all).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan role.")
		return
	}
	role, err := h.roleRow(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Role tersimpan, tetapi gagal dibaca ulang.")
		return
	}
	httpx.Created(w, role.json())
}

func (h *handler) updateRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	ctx := r.Context()
	role, err := h.roleRow(ctx, id)
	if err == errNotFound {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca role.")
		return
	}

	var raw rolePayload
	if !decode(w, r, &raw) {
		return
	}
	fields := map[string]string{}

	name := role.Name
	if raw.Name != "" {
		name = strings.TrimSpace(raw.Name)
		if name == "" {
			fields["name"] = "Nama role wajib diisi."
		} else if utf8.RuneCountInString(name) > 100 {
			fields["name"] = "Nama role maksimal 100 karakter."
		}
	}

	engines := role.Engines
	if len(raw.Engines) > 0 {
		normalized, ok := normalizeEngines(raw.Engines)
		if !ok {
			fields["engine_access"] = "Pilih minimal satu engine: core atau supervisor."
		} else {
			engines = normalized
		}
	}
	if role.IsSystem && len(raw.Engines) > 0 && !sameStrings(engines, role.Engines) {
		fields["engine_access"] = "Ruang kerja role sistem tidak dapat diubah."
	}

	all := role.AllPermissions
	if raw.AllPermissions != nil {
		all = *raw.AllPermissions
	}

	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	enginesJSON, _ := json.Marshal(engines)
	if _, err := h.deps.DB.ExecContext(ctx, `UPDATE roles SET name = $1, engine_access = $2::jsonb,
		all_permissions = $3, updated_at = NOW() WHERE id = $4`,
		name, string(enginesJSON), all, id); err != nil {
		h.fail(w, err, "Gagal menyimpan role.")
		return
	}

	updated, err := h.roleRow(ctx, id)
	if err != nil {
		h.fail(w, err, "Role tersimpan, tetapi gagal dibaca ulang.")
		return
	}
	httpx.Data(w, updated.json())
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (h *handler) deleteRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	ctx := r.Context()
	role, err := h.roleRow(ctx, id)
	if err == errNotFound {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal membaca role.")
		return
	}
	if role.IsSystem {
		httpx.Error(w, http.StatusConflict, "system_role",
			"Role sistem tidak dapat dihapus.")
		return
	}
	if role.UserCount > 0 {
		httpx.Error(w, http.StatusConflict, "role_in_use",
			"Role masih dipakai pengguna. Pindahkan penggunanya lebih dulu.")
		return
	}

	if _, err := h.deps.DB.ExecContext(ctx, `DELETE FROM roles WHERE id = $1`, id); err != nil {
		h.fail(w, err, "Gagal menghapus role.")
		return
	}
	httpx.OK(w, "Role dihapus.")
}

/* ------------------------------------------------------------- matriks -- */

func (h *handler) matrixItems(ctx context.Context, roleID int64) ([]matrixItem, error) {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT resource, can_view, can_create, can_update, can_delete
		FROM role_permissions WHERE role_id = $1 ORDER BY resource`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]matrixItem, 0, 64)
	for rows.Next() {
		var item matrixItem
		if err := rows.Scan(&item.Resource, &item.V, &item.C, &item.U, &item.D); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *handler) getRolePermissions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	if _, err := h.roleRow(r.Context(), id); err == errNotFound {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	} else if err != nil {
		h.fail(w, err, "Gagal membaca role.")
		return
	}

	items, err := h.matrixItems(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal membaca matriks izin.")
		return
	}
	httpx.Data(w, httpx.H{"items": items})
}

type matrixPayload struct {
	Items []matrixItem `json:"items"`
}

// normalizeMatrix menyesuaikan item dengan jenis bit resource di katalog:
// resource aksi hanya memakai satu bit, dan selalu disimpan dengan V=1.
func normalizeMatrix(catalog map[string]catalogItem, items []matrixItem) ([]matrixItem, []string) {
	byResource := make(map[string]matrixItem, len(items))
	unknown := make([]string, 0)
	for _, item := range items {
		resource := strings.TrimSpace(item.Resource)
		entry, ok := catalog[resource]
		if !ok {
			unknown = append(unknown, resource)
			continue
		}
		item.Resource = resource
		if entry.Mode == "action" {
			item = matrixItem{
				Resource: resource,
				V:        true,
				C:        entry.ActionBit == "create",
				U:        entry.ActionBit == "update",
				D:        entry.ActionBit == "delete",
			}
		}
		byResource[resource] = item
	}

	out := make([]matrixItem, 0, len(byResource))
	for _, item := range byResource {
		out = append(out, item)
	}
	return out, unknown
}

func (h *handler) putRolePermissions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	}
	ctx := r.Context()
	if _, err := h.roleRow(ctx, id); err == errNotFound {
		httpx.NotFound(w, "Role tidak ditemukan.")
		return
	} else if err != nil {
		h.fail(w, err, "Gagal membaca role.")
		return
	}

	var payload matrixPayload
	if !decode(w, r, &payload) {
		return
	}

	catalog, err := h.catalog(ctx)
	if err != nil {
		h.fail(w, err, "Gagal membaca katalog izin.")
		return
	}
	byResource := make(map[string]catalogItem, len(catalog))
	for _, entry := range catalog {
		byResource[entry.Resource] = entry
	}

	items, unknown := normalizeMatrix(byResource, payload.Items)
	if len(unknown) > 0 {
		httpx.FieldError(w, map[string]string{
			"items": "Resource tidak dikenal: " + strings.Join(unknown, ", "),
		})
		return
	}

	tx, err := h.tx(ctx)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, id); err != nil {
		h.fail(w, err, "Gagal menyimpan matriks izin.")
		return
	}
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_permissions
			(role_id, resource, can_view, can_create, can_update, can_delete)
			VALUES ($1,$2,$3,$4,$5,$6)`, id, item.Resource, item.V, item.C, item.U, item.D); err != nil {
			h.fail(w, err, "Gagal menyimpan matriks izin.")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan matriks izin.")
		return
	}

	saved, err := h.matrixItems(ctx, id)
	if err != nil {
		h.fail(w, err, "Matriks tersimpan, tetapi gagal dibaca ulang.")
		return
	}
	httpx.Data(w, httpx.H{"items": saved})
}
