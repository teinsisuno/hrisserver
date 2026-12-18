package iam

import (
	"database/sql"
	"testing"
	"time"
)

func TestUserRowJSONFormatsTimestampsInConfigLocation(t *testing.T) {
	wib := time.FixedZone("WIB", 7*60*60)
	u := userRow{
		ID:    1,
		Name:  "Uji",
		Email: "uji@contoh.id",
		LastLoginAt: sql.NullTime{Valid: true,
			Time: time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC)},
		CreatedAt: sql.NullTime{Valid: true,
			Time: time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC)},
	}
	payload := u.json(wib, nil, nil)
	if payload["last_login_at"] != "2026-12-18 17:30" {
		t.Fatalf("last_login_at = %v, mau 2026-12-18 17:30", payload["last_login_at"])
	}
	if payload["created_at"] != "2026-12-18 17:30" {
		t.Fatalf("created_at = %v, mau 2026-12-18 17:30", payload["created_at"])
	}

	empty := userRow{ID: 2, Name: "Kosong", Email: "k@contoh.id"}
	payload = empty.json(wib, nil, nil)
	if payload["last_login_at"] != nil || payload["created_at"] != nil {
		t.Fatalf("timestamp NULL harus null, dapat %v / %v", payload["last_login_at"], payload["created_at"])
	}
}
