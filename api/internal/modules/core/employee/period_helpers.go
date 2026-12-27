package employee

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/auth"
)

// workFieldError adalah penolakan validasi satu field yang berasal dari aturan
// periode/pengakhiran. Handler memetakannya ke respons 422 ber-kunci field.
type workFieldError struct {
	field   string
	message string
}

func (e *workFieldError) Error() string { return e.message }

func workReject(field, message string) error {
	return &workFieldError{field: field, message: message}
}

// rowQuerier dipenuhi *sql.DB dan *sql.Tx agar aturan yang sama bisa dijalankan
// di dalam maupun di luar transaksi.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// referenceExists memeriksa kode pada katalog referensi. activeOnly membatasi
// pada item aktif yang belum dihapus, dipakai untuk validasi input baru.
func referenceExists(ctx context.Context, q rowQuerier, group, code string, activeOnly bool) (bool, error) {
	if strings.TrimSpace(code) == "" {
		return false, nil
	}
	query := `SELECT EXISTS (SELECT 1 FROM reference_items
		WHERE group_code = $1 AND code = $2 AND deleted_at IS NULL`
	if activeOnly {
		query += ` AND is_active = TRUE`
	}
	query += `)`
	var exists bool
	if err := q.QueryRowContext(ctx, query, group, code).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// isActiveStatusWith memeriksa apakah kode adalah status kepegawaian aktif:
// ada di grup employment_status dan bukan kode terminasi (mis. contract_end
// ada di kedua grup).
func isActiveStatusWith(ctx context.Context, q rowQuerier, code string) (bool, error) {
	if strings.TrimSpace(code) == "" {
		return false, nil
	}
	var active bool
	err := q.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM reference_items
		        WHERE group_code = 'employment_status' AND code = $1
		          AND is_active = TRUE AND deleted_at IS NULL)
		AND NOT EXISTS (SELECT 1 FROM reference_items
		                WHERE group_code = 'termination_type' AND code = $1
		                  AND deleted_at IS NULL)`, code).Scan(&active)
	return active, err
}

func isSuperadmin(r *http.Request) bool {
	principal := auth.PrincipalFrom(r.Context())
	if principal == nil {
		return false
	}
	for _, role := range principal.Roles {
		if role.Code == "superadmin" {
			return true
		}
	}
	return false
}

func hasCorePermission(r *http.Request, resource string, action auth.Action) bool {
	principal := auth.PrincipalFrom(r.Context())
	if principal == nil {
		return false
	}
	return principal.Core.Bits(resource).Has(action)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func addDays(date string, days int) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return parsed.AddDate(0, 0, days).Format("2006-01-02")
}

func endOfMonth(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return time.Date(parsed.Year(), parsed.Month()+1, 0, 0, 0, 0, 0, time.UTC).
		Format("2006-01-02")
}

// contractEndDate menambah bulan dengan tanggal yang sama; bila tanggal itu
// tidak ada di bulan tujuan, dipakai hari terakhir bulan tujuan.
func contractEndDate(start string, months int) (string, error) {
	if months <= 0 {
		return "", fmt.Errorf("durasi kontrak harus lebih dari 0 bulan")
	}
	parsed, err := time.Parse("2006-01-02", start)
	if err != nil {
		return "", err
	}
	year, month, day := parsed.Date()
	firstOfTarget := time.Date(year, month+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstOfTarget.AddDate(0, 1, -1).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day, 0, 0, 0, 0, time.UTC).
		Format("2006-01-02"), nil
}

var resetTenureReasons = map[string]bool{
	"initial": true, "rehire": true, "no_status": true,
}

func resolveTenureStart(previousTenure, previousStart, reason, effective string) string {
	if resetTenureReasons[reason] {
		return effective
	}
	return firstNonEmpty(previousTenure, previousStart, effective)
}

// periodFitsEffective memvalidasi tanggal berlaku terhadap periode berjalan.
// allowEqual=true dipakai pengakhiran (boleh menutup pada tanggal mulai).
func periodFitsEffective(start, end, effective string, allowEqual bool) error {
	if effective == "" {
		return workReject("effective_date", "Tanggal berlaku wajib diisi.")
	}
	if end != "" && end < effective {
		return workReject("effective_date", fmt.Sprintf(
			"Tanggal berlaku (%s) berada setelah periode kerja terakhir berakhir (%s). Lakukan penempatan awal terlebih dahulu.",
			humanDate(effective), humanDate(end)))
	}
	if effective < start {
		return workReject("effective_date", fmt.Sprintf(
			"Tanggal berlaku (%s) lebih awal dari tanggal mulai periode berjalan (%s).",
			humanDate(effective), humanDate(start)))
	}
	if !allowEqual && effective == start {
		return workReject("effective_date", fmt.Sprintf(
			"Tanggal berlaku harus setelah tanggal mulai periode berjalan (%s). Pilih tanggal berikutnya.",
			humanDate(start)))
	}
	return nil
}

func humanDate(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	months := []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	return fmt.Sprintf("%d %s %d", parsed.Day(), months[int(parsed.Month())], parsed.Year())
}

func nullFloat(value sql.NullFloat64) any {
	if !value.Valid {
		return nil
	}
	return value.Float64
}

// nullableString membedakan "tidak dikirim", "null", dan string pada body JSON.
type nullableString struct {
	Set   bool
	Value *string
}

func (n *nullableString) UnmarshalJSON(body []byte) error {
	n.Set = true
	if string(body) == "null" {
		n.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

func (n nullableString) Any() any {
	if n.Value == nil {
		return nil
	}
	value := strings.TrimSpace(*n.Value)
	if value == "" {
		return nil
	}
	return value
}

// contractStatusLabel memetakan status kontrak turunan ke label tampilan.
func contractStatusLabel(status string) string {
	switch status {
	case "active":
		return "Berlaku"
	case "expiring_soon":
		return "Segera berakhir"
	case "expired":
		return "Berakhir"
	case "terminated":
		return "Dihentikan"
	case "draft":
		return "Draft"
	}
	return status
}

func contractStatusColor(status string) string {
	switch status {
	case "active":
		return "success"
	case "expiring_soon":
		return "warning"
	case "expired":
		return "danger"
	case "terminated":
		return "neutral"
	}
	return "neutral"
}
