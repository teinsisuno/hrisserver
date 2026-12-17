// Package supervisor adalah konteks engine audit.
//
// Modul di sini hanya boleh menyentuh tabel sup_* dan (saat menarik data)
// membaca tabel core yang ada di whitelist. Belum ada modul yang dipasang;
// engine ini disiapkan untuk fase F5.
package supervisor

import (
	"database/sql"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
)

type Deps struct {
	DB   *sql.DB
	Cfg  config.Config
	Auth *auth.Manager
}

// CoreTables adalah whitelist tabel core yang boleh dibaca engine supervisor
// saat menarik data (lihat docs/arsitektur.md §2.2).
var CoreTables = []string{
	"employees",
	"employee_profiles",
	"employee_work_histories",
	"employee_contracts",
	"leave_requests",
	"leave_types",
	"pay_periods",
	"pay_records",
	"work_bases",
	"departments",
	"positions",
}
