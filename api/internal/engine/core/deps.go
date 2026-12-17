// Package core adalah konteks engine core: dependensi yang boleh dipakai
// modul-modul operasional.
package core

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
