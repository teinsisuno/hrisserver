package integration

import (
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

func TestReferenceScheduleSettingsOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)

	status, body := do(t, env, admin, "GET", "/api/v1/core/references?group=gender", nil)
	if status != 200 {
		t.Fatalf("daftar referensi status %d body %v", status, body)
	}
	if len(dataList(t, body)) != 2 {
		t.Fatalf("referensi gender harus 2 item, dapat %d", len(dataList(t, body)))
	}

	status, body = do(t, env, admin, "POST", "/api/v1/core/references", map[string]any{
		"group_code": "gender", "code": "X", "label": "X", "sort_order": 99, "is_active": true,
	})
	if status != 201 {
		t.Fatalf("buat referensi status %d body %v", status, body)
	}

	status, body = do(t, env, admin, "PUT", "/api/v1/core/page-settings/core.test.pg", map[string]any{
		"settings": map[string]any{"page_size": 25},
	})
	if status != 200 {
		t.Fatalf("simpan page setting status %d body %v", status, body)
	}
	status, body = do(t, env, admin, "GET", "/api/v1/core/page-settings/core.test.pg", nil)
	if status != 200 {
		t.Fatalf("baca page setting status %d body %v", status, body)
	}
	settings, _ := dataMap(t, body)["settings"].(map[string]any)
	if size, _ := settings["page_size"].(float64); size != 25 {
		t.Fatalf("settings.page_size = %v, mau 25", settings["page_size"])
	}

	status, body = do(t, env, admin, "POST", "/api/v1/core/schedule/calendars", map[string]any{
		"code": "CAL-PG", "name": "Kalender PG", "year": 2026, "description": "",
		"weekend_days": []int{6, 7}, "half_day_days": []int{6},
		"is_default": false, "is_active": true,
	})
	if status != 201 {
		t.Fatalf("buat kalender status %d body %v", status, body)
	}
	cal := dataMap(t, body)
	calID := cal["id"]
	status, body = do(t, env, admin, "GET", "/api/v1/core/schedule/calendars/"+fmtID(calID), nil)
	if status != 200 {
		t.Fatalf("detail kalender status %d body %v", status, body)
	}
	weekend, _ := dataMap(t, body)["weekend_days"].([]any)
	half, _ := dataMap(t, body)["half_day_days"].([]any)
	if len(weekend) != 2 || len(half) != 1 {
		t.Fatalf("jsonb kalender tidak bulat: weekend=%v half=%v", weekend, half)
	}

	holiday := map[string]any{
		"date": "2026-12-25", "name": "Natal", "type": "nasional",
		"is_national_holiday": true, "is_company_holiday": false, "is_active": true,
	}
	path := "/api/v1/core/schedule/calendars/" + fmtID(calID) + "/holidays"
	status, body = do(t, env, admin, "POST", path, holiday)
	if status != 201 {
		t.Fatalf("buat hari libur status %d body %v", status, body)
	}
	status, body = do(t, env, admin, "POST", path, holiday)
	if status != 409 {
		t.Fatalf("hari libur duplikat harus 409, dapat %d body %v", status, body)
	}
	status, body = do(t, env, admin, "GET", path, nil)
	if status != 200 {
		t.Fatalf("daftar hari libur status %d", status)
	}
	list := dataList(t, body)
	if len(list) != 1 || list[0].(map[string]any)["date"] != "2026-12-25" {
		t.Fatalf("tanggal hari libur salah: %v", list)
	}
}
