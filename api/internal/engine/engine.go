// Package engine menandai mesin mana yang sedang melayani sebuah request.
//
// Satu aplikasi menjalankan dua engine: core (operasional penuh) dan
// supervisor (audit, tabel sup_*, perhitungan sendiri). Engine ditentukan
// oleh path API — bukan header — sehingga tidak ada state yang bisa basi.
package engine

import (
	"context"
	"net/http"
)

type Engine string

const (
	Core       Engine = "core"
	Supervisor Engine = "supervisor"
)

func (e Engine) Valid() bool {
	return e == Core || e == Supervisor
}

type ctxKey struct{}

func With(ctx context.Context, e Engine) context.Context {
	return context.WithValue(ctx, ctxKey{}, e)
}

// From mengembalikan engine pada context; kosong bila tidak ada.
func From(ctx context.Context) Engine {
	if value, ok := ctx.Value(ctxKey{}).(Engine); ok {
		return value
	}
	return ""
}

// Middleware menandai context request dengan engine tertentu. Dipasang
// sebelum RequireAuth dan RequireEngine pada subrouter engine.
func Middleware(e Engine) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(With(r.Context(), e)))
		})
	}
}
