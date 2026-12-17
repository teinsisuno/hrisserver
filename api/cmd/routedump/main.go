// Command routedump mencetak seluruh route terdaftar (METHOD PATH).
// Dipakai membandingkan cakupan endpoint antar fase.
package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/db"
	"github.com/hris-majalengka/api/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	conn, err := db.Open(cfg.DSN)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	handler := router.New(cfg, conn, auth.New(conn, cfg))
	routes, ok := handler.(chi.Routes)
	if !ok {
		panic("router bukan chi.Routes")
	}
	_ = chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		fmt.Printf("%-7s %s\n", method, route)
		return nil
	})
}
