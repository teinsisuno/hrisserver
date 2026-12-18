package main

import (
	"strings"
	"testing"
)

func TestConvertValueForTarget(t *testing.T) {
	if got, err := convertValue("boolean", int64(1)); err != nil || got != true {
		t.Fatalf("tinyint 1 → true, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("boolean", int64(0)); err != nil || got != false {
		t.Fatalf("tinyint 0 → false, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("boolean", nil); err != nil || got != nil {
		t.Fatalf("nil harus nil, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("boolean", []byte("1")); err != nil || got != true {
		t.Fatalf("byte 1 → true, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("jsonb", []byte(`["core"]`)); err != nil || got != `["core"]` {
		t.Fatalf("jsonb, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("text", []byte("halo")); err != nil || got != "halo" {
		t.Fatalf("text, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("bigint", int64(42)); err != nil || got != int64(42) {
		t.Fatalf("bigint, dapat %#v err %v", got, err)
	}
}

func TestSequenceResetSQLUsesBindParameters(t *testing.T) {
	got := sequenceResetSQL("users", "id")
	if !strings.Contains(got, "pg_get_serial_sequence($1, $2)") {
		t.Fatalf("nama tabel/kolom harus parameter bind, dapat: %s", got)
	}
	if strings.Contains(got, `pg_get_serial_sequence("`) {
		t.Fatalf("tidak boleh ada identifier ter-quote di argumen pg_get_serial_sequence: %s", got)
	}
	if !strings.Contains(got, `"users"`) || !strings.Contains(got, `"id"`) {
		t.Fatalf("MAX(...) harus memakai identifier ter-quote: %s", got)
	}
}

func TestTablesToCopyIntersectAndSkipMigrations(t *testing.T) {
	got := tablesToCopy(
		[]string{"users", "roles", "schema_migrations", "sisa_lama", "users"},
		[]string{"users", "roles", "branch"},
	)
	if len(got) != 2 || got[0] != "roles" || got[1] != "users" {
		t.Fatalf("dapat %v", got)
	}
}
