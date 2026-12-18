// Package iam mengelola pengguna, role, dan matriks izin untuk engine core.
//
// Modul ini hanya menyentuh tabel identitas (users, user_roles, roles,
// role_permissions, user_work_bases) dan katalog permissions.
package iam

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint User Manager pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.Group(func(ir chi.Router) {
		ir.With(auth.RequirePermission("user", auth.View)).Get("/users", h.listUsers)
		ir.With(auth.RequirePermission("user", auth.Create)).Post("/users", h.createUser)
		ir.With(auth.RequirePermission("user", auth.View)).Get("/users/{id}", h.getUser)
		ir.With(auth.RequirePermission("user", auth.Update)).Put("/users/{id}", h.updateUser)
		ir.With(auth.RequirePermission("user", auth.Delete)).Delete("/users/{id}", h.deleteUser)
		ir.With(auth.RequirePermission("user", auth.Update)).Post("/users/{id}/password", h.resetPassword)

		ir.With(auth.RequirePermission("role", auth.View)).Get("/roles", h.listRoles)
		ir.With(auth.RequirePermission("role", auth.Create)).Post("/roles", h.createRole)
		ir.With(auth.RequirePermission("role", auth.View)).Get("/roles/{id}", h.getRole)
		ir.With(auth.RequirePermission("role", auth.Update)).Put("/roles/{id}", h.updateRole)
		ir.With(auth.RequirePermission("role", auth.Delete)).Delete("/roles/{id}", h.deleteRole)

		// Matriks izin memakai resource `permission`: aksinya mengubah hak akses,
		// bukan mengubah role itu sendiri.
		ir.With(auth.RequirePermission("permission", auth.View)).Get("/roles/{id}/permissions", h.getRolePermissions)
		ir.With(auth.RequirePermission("permission", auth.Update)).Put("/roles/{id}/permissions", h.putRolePermissions)
		ir.With(auth.RequirePermission("permission", auth.View)).Get("/permissions", h.listPermissions)
	})
}

/* --------------------------------------------------------------- util -- */

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("iam: %s: %v", message, err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", message)
}

// decode membaca body JSON ke dst. Body rusak dibalas 422.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		httpx.FieldError(w, map[string]string{"body": "Data yang dikirim tidak dapat dibaca."})
		return false
	}
	return true
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	return id, err == nil && id > 0
}

type pagination struct {
	Page    int
	PerPage int
	Offset  int
}

func readPagination(r *http.Request) pagination {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return pagination{Page: page, PerPage: perPage, Offset: (page - 1) * perPage}
}

func (p pagination) meta(total int) httpx.H {
	lastPage := 1
	if total > 0 {
		lastPage = (total + p.PerPage - 1) / p.PerPage
	}
	return httpx.H{"page": p.Page, "per_page": p.PerPage, "total": total, "last_page": lastPage}
}

// placeholders menghasilkan "$1,$2,..." dan argumennya untuk klausa IN.
func placeholders(ids []int64) (string, []any) {
	if len(ids) == 0 {
		return "", nil
	}
	marks := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marks[i] = "$" + strconv.Itoa(i+1)
		args[i] = id
	}
	return strings.Join(marks, ","), args
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// countExisting menghitung berapa id yang benar-benar ada pada tabel.
func (h *handler) countExisting(ctx context.Context, query string, ids []int64) (int, error) {
	marks, args := placeholders(ids)
	if marks == "" {
		return 0, nil
	}
	var total int
	err := h.deps.DB.QueryRowContext(ctx, query+" IN ("+marks+")", args...).Scan(&total)
	return total, err
}

var (
	errNotFound       = errors.New("data tidak ditemukan")
	errLastSuperadmin = errors.New("superadmin terakhir")
)

func (h *handler) tx(ctx context.Context) (*sql.Tx, error) {
	return h.deps.DB.BeginTx(ctx, nil)
}
