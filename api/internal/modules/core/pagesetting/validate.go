package pagesetting

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// pageKeyPattern membatasi kunci halaman ke bentuk nama route: huruf kecil,
// angka, titik, garis bawah, dan tanda hubung. Contoh: `core.platform.pengguna`.
// Kunci yang bebas (spasi, huruf besar, garis miring) akan menghasilkan dua
// halaman berbagi pengaturan tanpa disadari.
var pageKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,149}$`)

// maxSettingsBytes membatasi ukuran nilai. Pengaturan halaman hanya berisi
// kolom tersembunyi, ukuran halaman, dan sejenisnya — 16 KB sudah longgar.
const maxSettingsBytes = 16 << 10

// normalizePageKey memangkas dan memvalidasi kunci halaman dari URL.
func normalizePageKey(raw string) (string, bool) {
	key := strings.TrimSpace(raw)
	if !pageKeyPattern.MatchString(key) {
		return "", false
	}
	return key, true
}

// validateSettings memastikan nilai berupa objek JSON yang wajar disimpan.
//
// Objek dipilih (bukan array/skalar) karena klien menyimpan preferensi
// bernama. `null` dan `[]` ditolak supaya "tidak ada pengaturan" tetap
// diwakili oleh tidak adanya baris, bukan oleh nilai kosong yang membingungkan.
func validateSettings(raw json.RawMessage) (json.RawMessage, string) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, "Pengaturan wajib dikirim sebagai objek JSON."
	}

	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return nil, "Pengaturan bukan JSON yang sah."
	}
	normalized := compact.Bytes()
	if normalized[0] != '{' {
		return nil, "Pengaturan harus berupa objek JSON, bukan array atau nilai tunggal."
	}
	if len(normalized) > maxSettingsBytes {
		return nil, "Pengaturan terlalu besar (maksimal 16 KB)."
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(normalized, &object); err != nil {
		return nil, "Pengaturan bukan objek JSON yang sah."
	}
	if object == nil {
		return nil, "Pengaturan harus berupa objek JSON."
	}

	// Disalin karena buffer `compact` dipakai ulang oleh pemanggil berikutnya.
	return json.RawMessage(append([]byte(nil), normalized...)), ""
}
