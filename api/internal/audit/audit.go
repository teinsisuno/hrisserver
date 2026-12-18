// Package audit menulis jejak perubahan ke tabel `audit_logs`.
//
// Tabel ini sudah dibaca dashboard, tetapi belum pernah ditulis modul core.
// Modul Data Master memakainya agar perubahan data induk — yang memengaruhi
// banyak modul lain — bisa ditelusuri. Penulisan dilakukan di dalam transaksi
// yang sama dengan perubahan datanya: kalau audit gagal, perubahan dibatalkan.
package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// Entry adalah satu baris audit. OldValues/NewValues boleh nil.
type Entry struct {
	UserID    int64
	Action    string
	Module    string
	ModelType string
	ModelID   int64
	OldValues any
	NewValues any
	IP        string
	UserAgent string
}

// Record menulis satu baris audit memakai transaksi yang sedang berjalan.
func Record(ctx context.Context, tx *sql.Tx, entry Entry) error {
	oldJSON, err := marshal(entry.OldValues)
	if err != nil {
		return err
	}
	newJSON, err := marshal(entry.NewValues)
	if err != nil {
		return err
	}

	var userID any
	if entry.UserID > 0 {
		userID = entry.UserID
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO audit_logs
		(context, user_id, action, module, model_type, model_id,
		 old_values, new_values, ip_address, user_agent, created_at, updated_at)
		VALUES ('main', $1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8, $9, NOW(), NOW())`,
		userID, entry.Action, entry.Module, entry.ModelType, entry.ModelID,
		jsonbParam(oldJSON), jsonbParam(newJSON), nullableText(entry.IP, 45), nullableText(entry.UserAgent, 500))
	return err
}

// FromRequest melengkapi IP dan User-Agent dari request HTTP.
func FromRequest(r *http.Request) (string, string) {
	if r == nil {
		return "", ""
	}
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	}
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			forwarded = first
		}
		ip = strings.TrimSpace(forwarded)
	}
	return ip, r.UserAgent()
}

func jsonbParam(value any) any {
	if value == nil {
		return nil
	}
	return value
}

func marshal(value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(body), nil
}

func nullableText(value string, max int) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if len(value) > max {
		value = value[:max]
	}
	return value
}
