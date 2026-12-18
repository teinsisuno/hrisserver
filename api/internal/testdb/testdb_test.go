package testdb

import "testing"

func TestMigrationsApplyAndAreIdempotent(t *testing.T) {
	env := New(t) // schema baru di TEST_DATABASE_DSN; skip bila env kosong
	var n int
	if err := env.DB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 11 { // 0001,0005,0020,0030,0040,0050,0060,0070,0080,0090,0100 (Task 3 menaikkan ke 19)
		t.Fatalf("migrasi terpasang = %d, mau 11", n)
	}
	res, err := runMigrationsForTest(t, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied != 0 || res.Skipped != 11 {
		t.Fatalf("jalan kedua harus melewati semua: %+v", res)
	}
}
