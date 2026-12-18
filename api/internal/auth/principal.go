package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/hris-majalengka/api/internal/engine"
	"github.com/hris-majalengka/api/internal/httpx"
)

// Action adalah bit izin V/C/U/D.
type Action string

const (
	View   Action = "view"
	Create Action = "create"
	Update Action = "update"
	Delete Action = "delete"
)

// Wildcard adalah kunci izin untuk role dengan roles.all_permissions = 1.
//
// Tujuannya: modul baru tidak boleh membuat superadmin kehilangan akses hanya
// karena baris seed-nya lupa ditambah. Baris matriks tetap disimpan apa adanya
// supaya layar matriks izin menampilkan centang yang sebenarnya.
const Wildcard = "*"

type Bits struct {
	V bool
	C bool
	U bool
	D bool
}

func (b Bits) Has(action Action) bool {
	switch action {
	case View:
		return b.V
	case Create:
		return b.C
	case Update:
		return b.U
	case Delete:
		return b.D
	}
	return false
}

// Perms memetakan nama resource ke bit-nya. Kunci Wildcard, bila ada, berlaku
// untuk resource apa pun.
type Perms map[string]Bits

// Bits mengembalikan bit untuk satu resource, dengan memperhatikan wildcard.
func (p Perms) Bits(resource string) Bits {
	if all, ok := p[Wildcard]; ok {
		return all
	}
	return p[resource]
}

type User struct {
	ID               int64
	Name             string
	Email            string
	EmployeeID       *int64
	Phone            *string
	IsActive         bool
	WorkBaseScopeAll bool
}

type Role struct {
	Code           string
	Name           string
	Engines        []string
	AllPermissions bool
}

// Principal adalah identitas lengkap satu request: user, role, akses engine,
// dan matriks izin untuk kedua engine.
type Principal struct {
	User    User
	Roles   []Role
	Engines map[engine.Engine]bool
	Core    Perms
	Sup     Perms
}

var allBits = Bits{V: true, C: true, U: true, D: true}

// Load membaca user beserta role dan matriks izinnya.
//
// Normalisasi dijalankan di sini: bila V = false maka C/U/D dipaksa false,
// walaupun di database tercatat aktif (docs/arsitektur.md §3.2).
//
// Load sengaja hanya menyentuh tabel identitas (users, roles, role_permissions).
// Tabel operasional seperti work_bases tidak dibaca di sini supaya login dan
// setiap request tidak ikut gagal ketika modul domain belum terpasang.
func Load(ctx context.Context, db *sql.DB, userID int64) (*Principal, error) {
	p := &Principal{
		Engines: map[engine.Engine]bool{},
		Core:    Perms{},
		Sup:     Perms{},
	}

	var employeeID sql.NullInt64
	var phone sql.NullString
	err := db.QueryRowContext(ctx, `SELECT id, name, email, employee_id, phone, is_active, work_base_scope_all
		FROM users WHERE id = $1 AND deleted_at IS NULL`, userID).
		Scan(&p.User.ID, &p.User.Name, &p.User.Email, &employeeID, &phone,
			&p.User.IsActive, &p.User.WorkBaseScopeAll)
	if err != nil {
		return nil, fmt.Errorf("muat user: %w", err)
	}
	if employeeID.Valid {
		p.User.EmployeeID = &employeeID.Int64
	}
	if phone.Valid {
		p.User.Phone = &phone.String
	}

	rows, err := db.QueryContext(ctx, `SELECT r.code, r.name, r.engine_access, r.all_permissions
		FROM roles r JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1 ORDER BY r.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("muat role: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var role Role
		var access []byte
		if err := rows.Scan(&role.Code, &role.Name, &access, &role.AllPermissions); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(access, &role.Engines)
		p.Roles = append(p.Roles, role)
		for _, name := range role.Engines {
			switch engine.Engine(name) {
			case engine.Core:
				p.Engines[engine.Core] = true
				if role.AllPermissions {
					p.Core[Wildcard] = allBits
				}
			case engine.Supervisor:
				p.Engines[engine.Supervisor] = true
				if role.AllPermissions {
					p.Sup[Wildcard] = allBits
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	permRows, err := db.QueryContext(ctx, `SELECT rp.resource, COALESCE(p.engine, ''),
			bool_or(rp.can_view), bool_or(rp.can_create), bool_or(rp.can_update), bool_or(rp.can_delete)
		FROM role_permissions rp
		JOIN user_roles ur ON ur.role_id = rp.role_id
		LEFT JOIN permissions p ON p.resource = rp.resource
		WHERE ur.user_id = $1
		GROUP BY rp.resource, p.engine`, userID)
	if err != nil {
		return nil, fmt.Errorf("muat izin: %w", err)
	}
	defer permRows.Close()
	for permRows.Next() {
		var resource, engineName string
		var v, c, u, d bool
		if err := permRows.Scan(&resource, &engineName, &v, &c, &u, &d); err != nil {
			return nil, err
		}
		bits := Bits{V: v, C: c, U: u, D: d}.normalized()
		if inSupervisor(engineName, resource) {
			p.Sup[resource] = bits
			continue
		}
		p.Core[resource] = bits
	}
	return p, permRows.Err()
}

// inSupervisor menentukan engine sebuah resource. Katalog permissions adalah
// sumber utama; awalan "sup." dipakai sebagai cadangan bila resource belum
// terdaftar di katalog (mis. baris lama sebelum katalog ada).
func inSupervisor(engineName, resource string) bool {
	switch engineName {
	case string(engine.Supervisor):
		return true
	case string(engine.Core):
		return false
	}
	return len(resource) > 4 && resource[:4] == "sup."
}

func (b Bits) normalized() Bits {
	if !b.V {
		return Bits{}
	}
	return b
}

// HasEngine melaporkan apakah user boleh masuk ke engine tertentu.
func (p *Principal) HasEngine(e engine.Engine) bool {
	return p != nil && p.Engines[e]
}

// DTO adalah bentuk JSON yang dipakai /api/v1/auth/me dan respons login.
func (p *Principal) DTO() httpx.H {
	roles := make([]httpx.H, 0, len(p.Roles))
	for _, role := range p.Roles {
		roles = append(roles, httpx.H{
			"code":            role.Code,
			"name":            role.Name,
			"all_permissions": role.AllPermissions,
		})
	}

	engineNames := make([]string, 0, len(p.Engines))
	for name := range p.Engines {
		engineNames = append(engineNames, string(name))
	}
	sort.Strings(engineNames)

	return httpx.H{
		"id":                  p.User.ID,
		"name":                p.User.Name,
		"email":               p.User.Email,
		"employee_id":         p.User.EmployeeID,
		"phone":               p.User.Phone,
		"is_active":           p.User.IsActive,
		"work_base_scope_all": p.User.WorkBaseScopeAll,
		"roles":               roles,
		"engine_access":       engineNames,
		"permissions": httpx.H{
			"core":       permsDTO(p.Core),
			"supervisor": permsDTO(p.Sup),
		},
	}
}

func permsDTO(perms Perms) httpx.H {
	out := httpx.H{}
	for resource, bits := range perms {
		out[resource] = httpx.H{"v": bits.V, "c": bits.C, "u": bits.U, "d": bits.D}
	}
	return out
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey{}).(*Principal)
	return p
}
