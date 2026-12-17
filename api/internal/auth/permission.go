package auth

import (
	"net/http"

	"github.com/hris-majalengka/api/internal/engine"
	"github.com/hris-majalengka/api/internal/httpx"
)

// RequirePermission memeriksa satu bit izin pada resource tertentu.
//
// Engine ditentukan dari context (dipasang middleware engine), karena matriks
// izin core dan supervisor terpisah.
func RequirePermission(resource string, action Action) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal := PrincipalFrom(r.Context())
			if principal == nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Sesi tidak ditemukan.")
				return
			}

			perms := principal.Core
			if engine.From(r.Context()) == engine.Supervisor {
				perms = principal.Sup
			}

			if !perms.Bits(resource).Has(action) {
				httpx.Forbidden(w, resource, string(action))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
