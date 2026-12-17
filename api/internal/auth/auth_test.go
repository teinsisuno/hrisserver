package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hris-majalengka/api/internal/engine"
)

func testManager() *Manager {
	return &Manager{
		secret:     []byte("0123456789abcdef0123456789abcdef"),
		ttl:        time.Hour,
		cookieName: "hris_session",
		loc:        time.UTC,
	}
}

func TestSessionRoundTrip(t *testing.T) {
	m := testManager()
	token := m.issue(42)

	userID, err := m.parse(token)
	if err != nil {
		t.Fatalf("parse token sah: %v", err)
	}
	if userID != 42 {
		t.Fatalf("user id = %d, ingin 42", userID)
	}

	if _, err := m.parse(token + "x"); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("token diubah harus ditolak, dapat %v", err)
	}
	if _, err := m.parse(""); !errors.Is(err, ErrNoSession) {
		t.Fatalf("token kosong harus ErrNoSession, dapat %v", err)
	}
}

func TestExpiredSession(t *testing.T) {
	m := testManager()
	payload := fmt.Sprintf("v1|7|%d", time.Now().Add(-time.Minute).Unix())
	token := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + m.sign(payload)

	if _, err := m.parse(token); !errors.Is(err, ErrSessionExpiry) {
		t.Fatalf("sesi kedaluwarsa harus ErrSessionExpiry, dapat %v", err)
	}
}

func TestNormalizedForcesActionsOff(t *testing.T) {
	if got := (Bits{V: false, C: true, U: true, D: true}).normalized(); got != (Bits{}) {
		t.Fatalf("V=false harus mematikan C/U/D, dapat %+v", got)
	}
	if got := (Bits{V: true, C: true}).normalized(); !got.C {
		t.Fatalf("V=true harus mempertahankan bit lain, dapat %+v", got)
	}
}

func principalWith(core, sup Perms, engines ...engine.Engine) *Principal {
	p := &Principal{Core: core, Sup: sup, Engines: map[engine.Engine]bool{}}
	for _, e := range engines {
		p.Engines[e] = true
	}
	return p
}

func requestWith(p *Principal, e engine.Engine) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	ctx := WithPrincipal(req.Context(), p)
	if e != "" {
		ctx = engine.With(ctx, e)
	}
	return req.WithContext(ctx)
}

func TestRequirePermissionCore(t *testing.T) {
	p := principalWith(Perms{"employee": {V: true}}, Perms{}, engine.Core)
	allow := RequirePermission("employee", View)(okHandler())

	rec := httptest.NewRecorder()
	allow.ServeHTTP(rec, requestWith(p, engine.Core))
	if rec.Code != http.StatusOK {
		t.Fatalf("view harus lolos, dapat %d", rec.Code)
	}

	deny := RequirePermission("employee", Create)(okHandler())
	rec = httptest.NewRecorder()
	deny.ServeHTTP(rec, requestWith(p, engine.Core))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("create tanpa bit harus 403, dapat %d", rec.Code)
	}
}

func TestRequirePermissionIsEngineAware(t *testing.T) {
	// Izin core tidak boleh bocor ke engine supervisor.
	p := principalWith(Perms{"report": {V: true}}, Perms{}, engine.Core, engine.Supervisor)

	rec := httptest.NewRecorder()
	RequirePermission("report", View)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Supervisor))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("izin core tidak boleh berlaku di supervisor, dapat %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	RequirePermission("report", View)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Core))
	if rec.Code != http.StatusOK {
		t.Fatalf("izin core harus berlaku di core, dapat %d", rec.Code)
	}
}

func TestRequireEngine(t *testing.T) {
	m := testManager()
	p := principalWith(Perms{}, Perms{}, engine.Core)

	rec := httptest.NewRecorder()
	m.RequireEngine(engine.Supervisor)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Supervisor))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("akses supervisor tanpa engine_access harus 403, dapat %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	m.RequireEngine(engine.Core)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Core))
	if rec.Code != http.StatusOK {
		t.Fatalf("akses core harus lolos, dapat %d", rec.Code)
	}
}

func TestCheckPasswordLaravelPrefix(t *testing.T) {
	hash, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !CheckPassword(hash, "rahasia123") {
		t.Fatal("password benar harus lolos")
	}
	if CheckPassword(hash, "salah") {
		t.Fatal("password salah harus ditolak")
	}
	// Laravel menyimpan $2y$; Go hanya menerima $2a$.
	laravel := "$2y$" + hash[4:]
	if !CheckPassword(laravel, "rahasia123") {
		t.Fatal("hash $2y$ harus tetap bisa diverifikasi")
	}
}

func TestWildcardAppliesToEveryResource(t *testing.T) {
	// Role dengan all_permissions = 1 mendapat kunci "*"; resource apa pun lolos.
	p := principalWith(Perms{Wildcard: {V: true, C: true, U: true, D: true}}, Perms{}, engine.Core)

	for _, resource := range []string{"employee", "modul.yang.belum.ada", "payroll.run.lock"} {
		rec := httptest.NewRecorder()
		RequirePermission(resource, Create)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Core))
		if rec.Code != http.StatusOK {
			t.Fatalf("wildcard harus meloloskan %s, dapat %d", resource, rec.Code)
		}
	}

	// Wildcard core tidak boleh membuka engine supervisor.
	rec := httptest.NewRecorder()
	RequirePermission("sup.reconcile", View)(okHandler()).ServeHTTP(rec, requestWith(p, engine.Supervisor))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("wildcard core tidak boleh berlaku di supervisor, dapat %d", rec.Code)
	}
}

func TestResolveWorkBase(t *testing.T) {
	one := []WorkBase{{ID: 1, Code: "KSM-A", Name: "Pabrik"}}
	two := append(append([]WorkBase{}, one...), WorkBase{ID: 2, Code: "KSM-B", Name: "Kantor"})

	base, err := resolveWorkBase(one, "")
	if err != nil || base == nil || base.ID != 1 {
		t.Fatalf("satu work base harus otomatis dipilih, dapat %+v / %v", base, err)
	}

	if base, err := resolveWorkBase(two, ""); err != nil || base != nil {
		t.Fatalf("dua work base tanpa pilihan harus dikembalikan kosong, dapat %+v / %v", base, err)
	}

	base, err = resolveWorkBase(two, "2")
	if err != nil || base == nil || base.ID != 2 {
		t.Fatalf("work base yang diizinkan harus dipilih, dapat %+v / %v", base, err)
	}

	if _, err := resolveWorkBase(two, "9"); !errors.Is(err, ErrWorkBaseInvalid) {
		t.Fatalf("work base di luar akses harus ErrWorkBaseInvalid, dapat %v", err)
	}
	if _, err := resolveWorkBase(two, "bukan-angka"); !errors.Is(err, ErrWorkBaseInvalid) {
		t.Fatalf("id tidak valid harus ErrWorkBaseInvalid, dapat %v", err)
	}
	if _, err := resolveWorkBase(nil, ""); !errors.Is(err, ErrNoWorkBase) {
		t.Fatalf("tanpa work base harus ErrNoWorkBase, dapat %v", err)
	}
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}
