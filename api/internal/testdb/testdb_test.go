package testdb

import "testing"

func TestMigrationsApplyAndAreIdempotent(t *testing.T) {
	env := New(t) // schema baru di TEST_DATABASE_DSN; skip bila env kosong
	var n int
	if err := env.DB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 19 {
		t.Fatalf("migrasi terpasang = %d, mau 19", n)
	}
	res, err := runMigrationsForTest(t, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied != 0 || res.Skipped != 19 {
		t.Fatalf("jalan kedua harus melewati semua: %+v", res)
	}
}

func TestFreshSchemaSeeds(t *testing.T) {
	env := New(t)
	exact := []struct {
		query string
		want  int
	}{
		{`SELECT COUNT(*) FROM roles`, 7},
		{`SELECT COUNT(*) FROM branch WHERE code = 'KSM'`, 1},
		{`SELECT COUNT(*) FROM work_bases WHERE code = 'BASE-01'`, 1},
		{`SELECT COUNT(*) FROM work_calendars WHERE is_default = TRUE`, 1},
		{`SELECT COUNT(*) FROM reference_items WHERE group_code = 'gender'`, 2},
	}
	for _, c := range exact {
		var got int
		if err := env.DB.QueryRow(c.query).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Fatalf("%s = %d, mau %d", c.query, got, c.want)
		}
	}
	var perms int
	if err := env.DB.QueryRow(`SELECT COUNT(*) FROM permissions`).Scan(&perms); err != nil {
		t.Fatal(err)
	}
	if perms != 104 { // katalog di 0050_iam.sql (103) + reference di 0112_master_permissions.sql (1)
		t.Fatalf("katalog permissions = %d, mau 104", perms)
	}
}
