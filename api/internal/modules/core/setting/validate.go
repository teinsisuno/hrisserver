package setting

import (
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// branchUpdate adalah body PUT /setting/branch.
//
// Semua field opsional dengan pola yang sama seperti User Manager: field yang
// tidak dikirim tidak diubah. Form mengirim semuanya — termasuk string kosong —
// supaya admin bisa mengosongkan sebuah kolom.
type branchUpdate struct {
	CompanyName   *string `json:"company_name"`
	Name          *string `json:"name"`
	Timezone      *string `json:"timezone"`
	Address       *string `json:"address"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
	Website       *string `json:"website"`
	NPWP          *string `json:"npwp"`
	PicName       *string `json:"pic_name"`
	HRManagerName *string `json:"hr_manager_name"`
}

// column adalah satu nilai siap tulis ke tabel `branch`.
type column struct {
	Name  string
	Value any // string, atau nil untuk NULL
}

const (
	maxNameLen    = 255
	maxTimezone   = 50
	maxAddressLen = 2000
	maxPhoneLen   = 50
	maxEmailLen   = 255
	maxWebsiteLen = 255
	maxNPWPLen    = 30
)

// normalizeBranch memvalidasi dan merapikan body PUT.
//
// Ia mengembalikan kolom yang boleh ditulis beserta peta field→pesan. Peta kosong
// berarti lolos. Aturan yang ditegakkan:
//
//   - nama perusahaan & nama cabang wajib; zona waktu harus bisa dimuat Go;
//   - email, situs, telepon divalidasi bentuknya, bukan hanya panjangnya;
//   - NPWP disimpan sebagai angka saja (15 atau 16 digit);
//   - nama PIC/HR Manager boleh kosong;
//   - string kosong pada kolom opsional disimpan sebagai NULL.
func normalizeBranch(in branchUpdate) ([]column, map[string]string) {
	fields := map[string]string{}
	cols := make([]column, 0, 10)

	// Nama perusahaan (badan hukum) wajib bila dikirim: ia yang tercetak di kop
	// dokumen, dan nilai kosong akan membuat dokumen resmi tanpa identitas.
	if in.CompanyName != nil {
		company := strings.TrimSpace(*in.CompanyName)
		switch {
		case company == "":
			fields["company_name"] = "Nama perusahaan wajib diisi."
		case utf8.RuneCountInString(company) > maxNameLen:
			fields["company_name"] = "Nama perusahaan maksimal 255 karakter."
		default:
			cols = append(cols, column{"company_name", company})
		}
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		switch {
		case name == "":
			fields["name"] = "Nama cabang wajib diisi."
		case utf8.RuneCountInString(name) > maxNameLen:
			fields["name"] = "Nama cabang maksimal 255 karakter."
		default:
			cols = append(cols, column{"name", name})
		}
	}

	if in.Timezone != nil {
		timezone := strings.TrimSpace(*in.Timezone)
		switch {
		case timezone == "":
			fields["timezone"] = "Zona waktu wajib dipilih."
		case len(timezone) > maxTimezone:
			fields["timezone"] = "Zona waktu terlalu panjang."
		default:
			if _, err := time.LoadLocation(timezone); err != nil {
				fields["timezone"] = "Zona waktu tidak dikenal (contoh: Asia/Jakarta)."
			} else {
				cols = append(cols, column{"timezone", timezone})
			}
		}
	}

	if in.Address != nil {
		address := strings.TrimSpace(*in.Address)
		if utf8.RuneCountInString(address) > maxAddressLen {
			fields["address"] = "Alamat maksimal 2000 karakter."
		} else {
			cols = append(cols, column{"address", nullable(address)})
		}
	}

	if in.Phone != nil {
		phone := strings.TrimSpace(*in.Phone)
		switch {
		case len(phone) > maxPhoneLen:
			fields["phone"] = "Telepon maksimal 50 karakter."
		case phone != "" && !validPhone(phone):
			fields["phone"] = "Telepon hanya boleh berisi angka, spasi, +, -, titik, dan tanda kurung."
		default:
			cols = append(cols, column{"phone", nullable(phone)})
		}
	}

	if in.Email != nil {
		email := strings.TrimSpace(*in.Email)
		switch {
		case email == "":
			cols = append(cols, column{"email", nil})
		case len(email) > maxEmailLen || !validEmail(email):
			fields["email"] = "Email tidak valid."
		default:
			cols = append(cols, column{"email", email})
		}
	}

	if in.Website != nil {
		website := strings.TrimSpace(*in.Website)
		switch {
		case website == "":
			cols = append(cols, column{"website", nil})
		case len(website) > maxWebsiteLen || !validWebsite(website):
			fields["website"] = "Situs harus berupa URL lengkap, diawali http:// atau https://."
		default:
			cols = append(cols, column{"website", website})
		}
	}

	if in.NPWP != nil {
		npwp := strings.TrimSpace(*in.NPWP)
		switch {
		case npwp == "":
			cols = append(cols, column{"npwp", nil})
		case len(npwp) > maxNPWPLen:
			fields["npwp"] = "NPWP terlalu panjang."
		default:
			digits, ok := normalizeNPWP(npwp)
			if !ok {
				fields["npwp"] = "NPWP harus 15 atau 16 angka (titik dan tanda hubung boleh)."
			} else {
				cols = append(cols, column{"npwp", digits})
			}
		}
	}

	// Nama penandatangan boleh dikosongkan (mis. cabang tanpa HR Manager);
	// dokumen tinggal tidak mencetak kolomnya.
	for _, person := range []struct {
		field  string
		value  *string
		column string
	}{
		{"pic_name", in.PicName, "pic_name"},
		{"hr_manager_name", in.HRManagerName, "hr_manager_name"},
	} {
		if person.value == nil {
			continue
		}
		name := strings.TrimSpace(*person.value)
		if utf8.RuneCountInString(name) > maxNameLen {
			fields[person.field] = "Nama maksimal 255 karakter."
			continue
		}
		cols = append(cols, column{person.column, nullable(name)})
	}

	return cols, fields
}

// nullable mengubah string kosong menjadi NULL agar kolom opsional tidak
// menyimpan "" dan "tidak diisi" tetap bisa dibedakan.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func validPhone(value string) bool {
	for _, char := range value {
		switch {
		case char >= '0' && char <= '9':
		case char == ' ' || char == '+' || char == '-' || char == '.':
		case char == '(' || char == ')':
		default:
			return false
		}
	}
	return true
}

// validEmail memakai parser standar dan menolak bentuk "Nama <email>" karena
// kolom ini menyimpan alamat saja.
func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

func validWebsite(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

// normalizeNPWP membuang pemisah lalu memastikan panjangnya 15 (NPWP lama)
// atau 16 digit (NPWP berbasis NIK).
func normalizeNPWP(value string) (string, bool) {
	var digits strings.Builder
	for _, char := range value {
		switch {
		case char >= '0' && char <= '9':
			digits.WriteRune(char)
		case char == '.' || char == '-' || char == ' ':
		default:
			return "", false
		}
	}
	normalized := digits.String()
	if len(normalized) != 15 && len(normalized) != 16 {
		return "", false
	}
	return normalized, true
}
