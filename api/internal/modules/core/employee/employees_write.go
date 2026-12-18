package employee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

var (
	employeeCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,49}$`)
	digitsPattern       = regexp.MustCompile(`^[0-9]+$`)
	emailPattern        = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

type employeeBody struct {
	Code *string `json:"employee_code"`
	NIP  *string `json:"nip"`
	NIK  *string `json:"nik"`
	Name *string `json:"name"`
}

type profileBody struct {
	Gender              *string `json:"gender"`
	PlaceOfBirth        *string `json:"place_of_birth"`
	DateOfBirth         *string `json:"date_of_birth"`
	Religion            *string `json:"religion"`
	BloodType           *string `json:"blood_type"`
	MaritalStatus       *string `json:"marital_status"`
	Address             *string `json:"address"`
	PostalCode          *string `json:"postal_code"`
	Phone               *string `json:"phone"`
	Email               *string `json:"email"`
	NPWP                *string `json:"npwp"`
	HasNPWP             *bool   `json:"has_npwp"`
	PTKP                *string `json:"ptkp"`
	BPJSKetenagakerjaan *string `json:"bpjs_ketenagakerjaan"`
	BPJSKesehatan       *string `json:"bpjs_kesehatan"`
	BankName            *string `json:"bank_name"`
	BankAccountNumber   *string `json:"bank_account_number"`
	BankAccountName     *string `json:"bank_account_name"`
	BankCabang          *string `json:"bank_cabang"`
}

type placementBody struct {
	WorkBaseID       *int64  `json:"work_base_id"`
	DepartmentID     *int64  `json:"department_id"`
	PositionID       *int64  `json:"position_id"`
	SalaryGradeID    *int64  `json:"salary_grade_id"`
	EmploymentStatus *string `json:"employment_status"`
	ContractType     *string `json:"contract_type"`
	PayrollCycle     *string `json:"payroll_cycle"`
	StartDate        *string `json:"start_date"`
	TenureStartDate  *string `json:"tenure_start_date"`
	ChangeReason     *string `json:"change_reason"`
	Notes            *string `json:"notes"`
}

type familyBody struct {
	Relation           *string `json:"relation"`
	Name               *string `json:"name"`
	Gender             *string `json:"gender"`
	NIK                *string `json:"nik"`
	DateOfBirth        *string `json:"date_of_birth"`
	Education          *string `json:"education"`
	Occupation         *string `json:"occupation"`
	IsDependent        *bool   `json:"is_dependent"`
	IsEmergencyContact *bool   `json:"is_emergency_contact"`
	EmergencyPhone     *string `json:"emergency_phone"`
}

type employeePayload struct {
	Employee  *employeeBody  `json:"employee"`
	Profile   *profileBody   `json:"profile"`
	Placement *placementBody `json:"placement"`
	Families  []familyBody   `json:"families"`
}

type employeeInput struct {
	Code string
	NIP  *string
	NIK  *string
	Name string
}

type profileInput struct {
	Gender              *string
	PlaceOfBirth        *string
	DateOfBirth         *string
	Religion            *string
	BloodType           *string
	MaritalStatus       *string
	Address             *string
	PostalCode          *string
	Phone               *string
	Email               *string
	NPWP                *string
	HasNPWP             bool
	PTKP                *string
	BPJSKetenagakerjaan *string
	BPJSKesehatan       *string
	BankName            *string
	BankAccountNumber   *string
	BankAccountName     *string
	BankCabang          *string
}

type placementInput struct {
	WorkBaseID       int64
	DepartmentID     int64
	PositionID       int64
	SalaryGradeID    *int64
	EmploymentStatus string
	ContractType     *string
	PayrollCycle     *string
	StartDate        string
	TenureStartDate  *string
	ChangeReason     string
	Notes            *string
}

type familyInput struct {
	Relation           string
	Name               string
	Gender             *string
	NIK                *string
	DateOfBirth        *string
	Education          *string
	Occupation         *string
	IsDependent        bool
	IsEmergencyContact bool
	EmergencyPhone     *string
}

/* ------------------------------------------------------------ validasi -- */

func (h *handler) validateEmployee(ctx context.Context, body *employeeBody, existing *employeeRow) (employeeInput, map[string]string, error) {
	fields := map[string]string{}
	in := employeeInput{}
	if existing != nil {
		in.Code = existing.Code
		in.NIP = stringPtr(existing.NIP)
		in.NIK = stringPtr(existing.NIK)
		in.Name = existing.Name
	}

	if body.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*body.Code))
		switch {
		case code == "":
			// Biarkan kosong: dibuat otomatis saat simpan.
		case !employeeCodePattern.MatchString(code):
			fields["employee_code"] = "Kode 2–50 karakter: huruf besar, angka, garis bawah, dan tanda hubung."
		case existing != nil && code != existing.Code:
			fields["employee_code"] = "Kode karyawan tidak dapat diubah."
		default:
			in.Code = code
		}
	}

	if body.Name != nil {
		name := strings.TrimSpace(*body.Name)
		switch {
		case name == "":
			fields["name"] = "Nama karyawan wajib diisi."
		case utf8.RuneCountInString(name) > 200:
			fields["name"] = "Nama maksimal 200 karakter."
		default:
			in.Name = name
		}
	} else if existing == nil {
		fields["name"] = "Nama karyawan wajib diisi."
	}

	if body.NIP != nil {
		value := strings.TrimSpace(*body.NIP)
		switch {
		case value == "":
			in.NIP = nil
		case utf8.RuneCountInString(value) > 50:
			fields["nip"] = "NIP maksimal 50 karakter."
		default:
			in.NIP = &value
		}
	}
	if body.NIK != nil {
		value := strings.TrimSpace(*body.NIK)
		switch {
		case value == "":
			in.NIK = nil
		case len(value) != 16 || !digitsPattern.MatchString(value):
			fields["nik"] = "NIK harus 16 digit angka."
		default:
			in.NIK = &value
		}
	}

	if len(fields) == 0 {
		if in.Code != "" {
			var used int
			query := `SELECT COUNT(*) FROM employees WHERE employee_code = $1`
			args := []any{in.Code}
			if existing != nil {
				query += ` AND id <> $2`
				args = append(args, existing.ID)
			}
			if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
				return in, nil, err
			}
			if used > 0 {
				fields["employee_code"] = "Kode sudah dipakai karyawan lain."
			}
		}
		for field, value := range map[string]*string{"nip": in.NIP, "nik": in.NIK} {
			if value == nil {
				continue
			}
			var used int
			column := field
			query := `SELECT COUNT(*) FROM employees WHERE ` + column + ` = $1`
			args := []any{*value}
			if existing != nil {
				query += ` AND id <> $2`
				args = append(args, existing.ID)
			}
			if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
				return in, nil, err
			}
			if used > 0 {
				fields[field] = strings.ToUpper(field) + " sudah dipakai karyawan lain."
			}
		}
	}
	return in, fields, nil
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid || value.String == "" {
		return nil
	}
	return &value.String
}

func (h *handler) validateProfile(ctx context.Context, body *profileBody, existing *profileInput) (profileInput, map[string]string, error) {
	fields := map[string]string{}
	in := profileInput{}
	if existing != nil {
		in = *existing
	}
	if body == nil {
		return in, fields, nil
	}

	text := func(value *string, field string, max int) *string {
		if value == nil {
			return nil
		}
		trimmed := strings.TrimSpace(*value)
		if trimmed == "" {
			return nil
		}
		if utf8.RuneCountInString(trimmed) > max {
			fields[field] = fmt.Sprintf("Maksimal %d karakter.", max)
			return nil
		}
		return &trimmed
	}

	if body.Gender != nil {
		value := strings.ToUpper(strings.TrimSpace(*body.Gender))
		if value != "" {
			ok, err := h.activeReference(ctx, "gender", value)
			if err != nil {
				return in, nil, err
			}
			if !ok {
				fields["gender"] = "Jenis kelamin tidak dikenal."
			} else {
				in.Gender = &value
			}
		} else {
			in.Gender = nil
		}
	}
	if body.PlaceOfBirth != nil {
		in.PlaceOfBirth = text(body.PlaceOfBirth, "place_of_birth", 100)
	}
	if body.DateOfBirth != nil {
		value := strings.TrimSpace(*body.DateOfBirth)
		if value == "" {
			in.DateOfBirth = nil
		} else if parsed, ok := parseDate(value); !ok {
			fields["date_of_birth"] = "Tanggal lahir tidak valid (YYYY-MM-DD)."
		} else if parsed.After(today(h.deps.Cfg.Location())) {
			fields["date_of_birth"] = "Tanggal lahir tidak boleh di masa depan."
		} else if parsed.Year() < 1900 {
			fields["date_of_birth"] = "Tanggal lahir tidak masuk akal."
		} else {
			in.DateOfBirth = &value
		}
	}
	refFields := map[string]struct {
		value *string
		group string
		max   int
	}{
		"religion":       {body.Religion, "religion", 50},
		"blood_type":     {body.BloodType, "blood_type", 5},
		"marital_status": {body.MaritalStatus, "marital_status", 20},
		"ptkp":           {body.PTKP, "ptkp", 10},
		"bank_name":      {body.BankName, "bank", 100},
	}
	for field, spec := range refFields {
		if spec.value == nil {
			continue
		}
		value := strings.TrimSpace(*spec.value)
		if value == "" {
			continue
		}
		if utf8.RuneCountInString(value) > spec.max {
			fields[field] = "Teks terlalu panjang."
			continue
		}
		ok, err := h.activeReference(ctx, spec.group, value)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields[field] = "Nilai tidak dikenal pada katalog referensi."
			continue
		}
		switch field {
		case "religion":
			in.Religion = &value
		case "blood_type":
			in.BloodType = &value
		case "marital_status":
			in.MaritalStatus = &value
		case "ptkp":
			in.PTKP = &value
		case "bank_name":
			in.BankName = &value
		}
	}
	if body.Address != nil {
		in.Address = text(body.Address, "address", 2000)
	}
	if body.PostalCode != nil {
		in.PostalCode = text(body.PostalCode, "postal_code", 20)
	}
	if body.Phone != nil {
		in.Phone = text(body.Phone, "phone", 50)
	}
	if body.Email != nil {
		value := strings.TrimSpace(*body.Email)
		if value == "" {
			in.Email = nil
		} else if utf8.RuneCountInString(value) > 200 || !emailPattern.MatchString(value) {
			fields["email"] = "Format email tidak valid."
		} else {
			in.Email = &value
		}
	}
	if body.NPWP != nil {
		in.NPWP = text(body.NPWP, "npwp", 50)
	}
	if body.HasNPWP != nil {
		in.HasNPWP = *body.HasNPWP
	} else if body.NPWP != nil {
		in.HasNPWP = in.NPWP != nil
	}
	if body.BPJSKetenagakerjaan != nil {
		in.BPJSKetenagakerjaan = text(body.BPJSKetenagakerjaan, "bpjs_ketenagakerjaan", 50)
	}
	if body.BPJSKesehatan != nil {
		in.BPJSKesehatan = text(body.BPJSKesehatan, "bpjs_kesehatan", 50)
	}
	if body.BankAccountNumber != nil {
		in.BankAccountNumber = text(body.BankAccountNumber, "bank_account_number", 100)
	}
	if body.BankAccountName != nil {
		in.BankAccountName = text(body.BankAccountName, "bank_account_name", 200)
	}
	if body.BankCabang != nil {
		in.BankCabang = text(body.BankCabang, "bank_cabang", 100)
	}

	return in, fields, nil
}

func (h *handler) validatePlacement(ctx context.Context, body *placementBody) (placementInput, map[string]string, error) {
	fields := map[string]string{}
	in := placementInput{ChangeReason: "initial"}
	if body == nil {
		fields["placement"] = "Data penempatan wajib diisi."
		return in, fields, nil
	}

	if body.WorkBaseID == nil || *body.WorkBaseID <= 0 {
		fields["work_base_id"] = "Work base wajib dipilih."
	} else {
		in.WorkBaseID = *body.WorkBaseID
	}

	if body.DepartmentID == nil || *body.DepartmentID <= 0 {
		fields["department_id"] = "Bagian wajib dipilih."
	} else {
		var active int
		if err := h.deps.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM departments WHERE id = $1 AND is_active = TRUE AND deleted_at IS NULL`,
			*body.DepartmentID).Scan(&active); err != nil {
			return in, nil, err
		}
		if active == 0 {
			fields["department_id"] = "Bagian tidak ditemukan atau nonaktif."
		}
		in.DepartmentID = *body.DepartmentID
	}

	if body.PositionID == nil || *body.PositionID <= 0 {
		fields["position_id"] = "Jabatan wajib dipilih."
	} else if in.DepartmentID > 0 {
		var count int
		if err := h.deps.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM positions
			 WHERE id = $1 AND department_id = $2 AND is_active = TRUE AND deleted_at IS NULL`,
			*body.PositionID, in.DepartmentID).Scan(&count); err != nil {
			return in, nil, err
		}
		if count == 0 {
			fields["position_id"] = "Jabatan tidak sesuai dengan bagian yang dipilih."
		}
		in.PositionID = *body.PositionID
	}

	if body.SalaryGradeID != nil && *body.SalaryGradeID > 0 {
		var count int
		if err := h.deps.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM salary_grades WHERE id = $1 AND deleted_at IS NULL`,
			*body.SalaryGradeID).Scan(&count); err != nil {
			return in, nil, err
		}
		if count == 0 {
			fields["salary_grade_id"] = "Golongan gaji tidak ditemukan."
		} else {
			in.SalaryGradeID = body.SalaryGradeID
		}
	}

	if body.EmploymentStatus == nil || strings.TrimSpace(*body.EmploymentStatus) == "" {
		fields["employment_status"] = "Status kepegawaian wajib dipilih."
	} else {
		value := strings.TrimSpace(*body.EmploymentStatus)
		ok, err := h.activeReference(ctx, "employment_status", value)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["employment_status"] = "Status kepegawaian tidak dikenal."
		}
		in.EmploymentStatus = value
	}

	if body.ContractType != nil {
		value := strings.TrimSpace(*body.ContractType)
		if value != "" {
			ok, err := h.activeReference(ctx, "contract_type", value)
			if err != nil {
				return in, nil, err
			}
			if !ok {
				fields["contract_type"] = "Tipe kontrak tidak dikenal."
			} else {
				in.ContractType = &value
			}
		}
	}
	if in.EmploymentStatus == "contract" && in.ContractType == nil && fields["contract_type"] == "" {
		fields["contract_type"] = "Tipe kontrak wajib diisi untuk status Kontrak."
	}

	if body.PayrollCycle != nil {
		value := strings.TrimSpace(*body.PayrollCycle)
		if value != "" {
			ok, err := h.activeReference(ctx, "payroll_cycle", value)
			if err != nil {
				return in, nil, err
			}
			if !ok {
				fields["payroll_cycle"] = "Siklus payroll tidak dikenal."
			} else {
				in.PayrollCycle = &value
			}
		}
	}

	if body.StartDate == nil || strings.TrimSpace(*body.StartDate) == "" {
		fields["start_date"] = "Tanggal mulai wajib diisi."
	} else if parsed, ok := parseDate(*body.StartDate); !ok {
		fields["start_date"] = "Tanggal mulai tidak valid (YYYY-MM-DD)."
	} else if parsed.Before(time.Date(1950, 1, 1, 0, 0, 0, 0, parsed.Location())) {
		fields["start_date"] = "Tanggal mulai tidak masuk akal."
	} else if parsed.After(today(h.deps.Cfg.Location()).AddDate(2, 0, 0)) {
		fields["start_date"] = "Tanggal mulai terlalu jauh di masa depan."
	} else {
		in.StartDate = parsed.Format("2006-01-02")
	}

	if body.TenureStartDate != nil && strings.TrimSpace(*body.TenureStartDate) != "" {
		if parsed, ok := parseDate(*body.TenureStartDate); !ok {
			fields["tenure_start_date"] = "Acuan masa kerja tidak valid (YYYY-MM-DD)."
		} else {
			value := parsed.Format("2006-01-02")
			in.TenureStartDate = &value
		}
	}

	if body.ChangeReason != nil && strings.TrimSpace(*body.ChangeReason) != "" {
		value := strings.TrimSpace(*body.ChangeReason)
		ok, err := h.activeReference(ctx, "change_reason", value)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["change_reason"] = "Alasan perubahan tidak dikenal."
		} else {
			in.ChangeReason = value
		}
	}

	if body.Notes != nil {
		value := strings.TrimSpace(*body.Notes)
		if utf8.RuneCountInString(value) > 2000 {
			fields["notes"] = "Catatan maksimal 2000 karakter."
		} else if value != "" {
			in.Notes = &value
		}
	}

	return in, fields, nil
}

var familyRelations = map[string]bool{
	"spouse": true, "child": true, "parent": true, "sibling": true, "other": true,
}

func (h *handler) validateFamily(body familyBody) (familyInput, map[string]string, error) {
	fields := map[string]string{}
	in := familyInput{}
	if body.Relation == nil || !familyRelations[strings.TrimSpace(*body.Relation)] {
		fields["relation"] = "Hubungan keluarga tidak dikenal."
	} else {
		in.Relation = strings.TrimSpace(*body.Relation)
	}
	if body.Name == nil || strings.TrimSpace(*body.Name) == "" {
		fields["name"] = "Nama anggota keluarga wajib diisi."
	} else if utf8.RuneCountInString(strings.TrimSpace(*body.Name)) > 200 {
		fields["name"] = "Nama maksimal 200 karakter."
	} else {
		in.Name = strings.TrimSpace(*body.Name)
	}
	if body.Gender != nil {
		value := strings.ToUpper(strings.TrimSpace(*body.Gender))
		if value != "" && value != "L" && value != "P" {
			fields["gender"] = "Jenis kelamin hanya L atau P."
		} else if value != "" {
			in.Gender = &value
		}
	}
	if body.NIK != nil {
		value := strings.TrimSpace(*body.NIK)
		if utf8.RuneCountInString(value) > 50 {
			fields["nik"] = "NIK maksimal 50 karakter."
		} else if value != "" {
			in.NIK = &value
		}
	}
	if body.DateOfBirth != nil && strings.TrimSpace(*body.DateOfBirth) != "" {
		parsed, ok := parseDate(*body.DateOfBirth)
		if !ok {
			fields["date_of_birth"] = "Tanggal lahir tidak valid (YYYY-MM-DD)."
		} else if parsed.After(today(h.deps.Cfg.Location())) {
			fields["date_of_birth"] = "Tanggal lahir tidak boleh di masa depan."
		} else {
			value := parsed.Format("2006-01-02")
			in.DateOfBirth = &value
		}
	}
	if body.Education != nil {
		value := strings.TrimSpace(*body.Education)
		if utf8.RuneCountInString(value) > 100 {
			fields["education"] = "Pendidikan maksimal 100 karakter."
		} else if value != "" {
			in.Education = &value
		}
	}
	if body.Occupation != nil {
		value := strings.TrimSpace(*body.Occupation)
		if utf8.RuneCountInString(value) > 100 {
			fields["occupation"] = "Pekerjaan maksimal 100 karakter."
		} else if value != "" {
			in.Occupation = &value
		}
	}
	if body.IsDependent != nil {
		in.IsDependent = *body.IsDependent
	}
	if body.IsEmergencyContact != nil {
		in.IsEmergencyContact = *body.IsEmergencyContact
	}
	if body.EmergencyPhone != nil {
		value := strings.TrimSpace(*body.EmergencyPhone)
		if utf8.RuneCountInString(value) > 50 {
			fields["emergency_phone"] = "Telepon darurat maksimal 50 karakter."
		} else if value != "" {
			in.EmergencyPhone = &value
		}
	}
	return in, fields, nil
}

/* -------------------------------------------------------------- simpan -- */

func nextEmployeeCode(tx *sql.Tx, now time.Time) (string, error) {
	prefix := "EMP" + now.Format("06")
	var last string
	err := tx.QueryRow(`SELECT employee_code FROM employees
		WHERE employee_code LIKE $1 ORDER BY employee_code DESC LIMIT 1 FOR UPDATE`,
		prefix+"%").Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return prefix + "0001", nil
	}
	if err != nil {
		return "", err
	}
	suffix := strings.TrimPrefix(last, prefix)
	number, err := strconv.Atoi(suffix)
	if err != nil {
		number = 0
	}
	if number >= 9999 {
		return "", fmt.Errorf("nomor urut kode karyawan tahun ini habis")
	}
	return fmt.Sprintf("%s%04d", prefix, number+1), nil
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var payload employeePayload
	if !decode(w, r, &payload) {
		return
	}
	fields := map[string]string{}
	if payload.Employee == nil {
		fields["employee"] = "Data karyawan wajib diisi."
	}
	if payload.Placement == nil {
		fields["placement"] = "Data penempatan wajib diisi."
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	employeeIn, f1, err := h.validateEmployee(r.Context(), payload.Employee, nil)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa karyawan.")
		return
	}
	profileIn, f2, err := h.validateProfile(r.Context(), payload.Profile, nil)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa profil karyawan.")
		return
	}
	placementIn, f3, err := h.validatePlacement(r.Context(), payload.Placement)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa penempatan.")
		return
	}
	if err := h.ensureWorkBase(r, placementIn.WorkBaseID); err != nil {
		f3["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
	}
	families := make([]familyInput, 0, len(payload.Families))
	for i, family := range payload.Families {
		in, f, err := h.validateFamily(family)
		if err != nil {
			h.fail(w, err, "Gagal memeriksa keluarga.")
			return
		}
		for key, message := range f {
			f3[fmt.Sprintf("families.%d.%s", i, key)] = message
		}
		families = append(families, in)
	}

	merge := func(dst, src map[string]string) {
		for key, value := range src {
			dst[key] = value
		}
	}
	merge(fields, f1)
	merge(fields, f2)
	merge(fields, f3)
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if employeeIn.Code == "" {
		code, err := nextEmployeeCode(tx, time.Now().In(h.deps.Cfg.Location()))
		if err != nil {
			h.fail(w, err, "Gagal membuat kode karyawan.")
			return
		}
		employeeIn.Code = code
	}

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO employees
		(uuid, employee_code, nip, nik, name, is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, TRUE, $5, $6) RETURNING id`,
		employeeIn.Code, employeeIn.NIP, employeeIn.NIK, employeeIn.Name, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		if field, ok := duplicateField(err); ok {
			httpx.FieldError(w, map[string]string{field: "Nilai sudah dipakai karyawan lain."})
			return
		}
		h.fail(w, err, "Gagal menyimpan karyawan.")
		return
	}

	if err := insertProfile(r.Context(), tx, id, profileIn, actorID(r)); err != nil {
		h.fail(w, err, "Gagal menyimpan profil karyawan.")
		return
	}
	if err := insertPlacement(r.Context(), tx, id, placementIn, actorID(r)); err != nil {
		h.fail(w, err, "Gagal menyimpan penempatan karyawan.")
		return
	}
	for _, family := range families {
		if _, err := insertFamily(r.Context(), tx, id, family, actorID(r)); err != nil {
			h.fail(w, err, "Gagal menyimpan keluarga karyawan.")
			return
		}
	}
	if err := h.record(r, tx, "create", "employee", id, nil, httpx.H{
		"employee": employeeIn, "profile": profileIn,
		"placement": placementIn, "families": families,
	}); err != nil {
		h.fail(w, err, "Gagal mencatat audit karyawan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan karyawan.")
		return
	}

	h.respondCreated(w, r, id)
}

func insertProfile(ctx context.Context, tx *sql.Tx, employeeID int64, in profileInput, actor int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO employee_profiles
		(uuid, employee_id, gender, place_of_birth, date_of_birth, religion, blood_type,
		 marital_status, address, postal_code, phone, email, npwp, has_npwp, ptkp,
		 bpjs_ketenagakerjaan, bpjs_kesehatan, bank_name, bank_account_number,
		 bank_account_name, bank_cabang, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`,
		employeeID, in.Gender, in.PlaceOfBirth, in.DateOfBirth, in.Religion, in.BloodType,
		in.MaritalStatus, in.Address, in.PostalCode, in.Phone, in.Email, in.NPWP, in.HasNPWP,
		in.PTKP, in.BPJSKetenagakerjaan, in.BPJSKesehatan, in.BankName, in.BankAccountNumber,
		in.BankAccountName, in.BankCabang, actor, actor)
	return err
}

func insertPlacement(ctx context.Context, tx *sql.Tx, employeeID int64, in placementInput, actor int64) error {
	tenure := any(nil)
	if in.TenureStartDate != nil {
		tenure = *in.TenureStartDate
	} else {
		tenure = in.StartDate
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO employee_work_histories
		(uuid, employee_id, work_base_id, department_id, position_id, salary_grade_id,
		 employment_status, contract_type, payroll_cycle, start_date, tenure_start_date,
		 change_reason, notes, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		employeeID, in.WorkBaseID, in.DepartmentID, in.PositionID, in.SalaryGradeID,
		in.EmploymentStatus, in.ContractType, in.PayrollCycle, in.StartDate, tenure,
		in.ChangeReason, in.Notes, actor, actor)
	return err
}

func insertFamily(ctx context.Context, tx *sql.Tx, employeeID int64, in familyInput, actor int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO employee_families
		(uuid, employee_id, relation, name, gender, nik, date_of_birth, education,
		 occupation, is_dependent, is_emergency_contact, emergency_phone, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`,
		employeeID, in.Relation, in.Name, in.Gender, in.NIK, in.DateOfBirth,
		in.Education, in.Occupation, in.IsDependent, in.IsEmergencyContact, in.EmergencyPhone,
		actor, actor).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (h *handler) respondCreated(w http.ResponseWriter, r *http.Request, id int64) {
	row, err := h.readEmployee(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan yang baru disimpan.")
		return
	}
	httpx.Created(w, h.employeeDTO(row))
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	existing, err := h.readEmployee(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}

	var payload employeePayload
	if !decode(w, r, &payload) {
		return
	}
	if payload.Employee == nil {
		payload.Employee = &employeeBody{}
	}
	employeeIn, f1, err := h.validateEmployee(r.Context(), payload.Employee, existing)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa karyawan.")
		return
	}
	profileExisting, err := h.readProfileInput(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat profil karyawan.")
		return
	}
	profileIn, f2, err := h.validateProfile(r.Context(), payload.Profile, &profileExisting)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa profil karyawan.")
		return
	}
	if len(f1) > 0 || len(f2) > 0 {
		for key, value := range f2 {
			f1[key] = value
		}
		httpx.FieldError(w, f1)
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(r.Context(), `UPDATE employees SET
		nip = $1, nik = $2, name = $3, updated_by = $4, updated_at = NOW()
		WHERE id = $5 AND deleted_at IS NULL`,
		employeeIn.NIP, employeeIn.NIK, employeeIn.Name, actorID(r), id); err != nil {
		if field, ok := duplicateField(err); ok {
			httpx.FieldError(w, map[string]string{field: "Nilai sudah dipakai karyawan lain."})
			return
		}
		h.fail(w, err, "Gagal menyimpan karyawan.")
		return
	}
	if err := updateProfile(r.Context(), tx, id, profileIn); err != nil {
		h.fail(w, err, "Gagal menyimpan profil karyawan.")
		return
	}
	if err := h.record(r, tx, "update", "employee", id, existing, employeeIn); err != nil {
		h.fail(w, err, "Gagal mencatat audit karyawan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan karyawan.")
		return
	}

	h.get(w, r)
}

func updateProfile(ctx context.Context, tx *sql.Tx, employeeID int64, in profileInput) error {
	_, err := tx.ExecContext(ctx, `UPDATE employee_profiles SET
		gender = $1, place_of_birth = $2, date_of_birth = $3, religion = $4, blood_type = $5,
		marital_status = $6, address = $7, postal_code = $8, phone = $9, email = $10, npwp = $11,
		has_npwp = $12, ptkp = $13, bpjs_ketenagakerjaan = $14, bpjs_kesehatan = $15, bank_name = $16,
		bank_account_number = $17, bank_account_name = $18, bank_cabang = $19, updated_at = NOW()
		WHERE employee_id = $20 AND deleted_at IS NULL`,
		in.Gender, in.PlaceOfBirth, in.DateOfBirth, in.Religion, in.BloodType,
		in.MaritalStatus, in.Address, in.PostalCode, in.Phone, in.Email, in.NPWP,
		in.HasNPWP, in.PTKP, in.BPJSKetenagakerjaan, in.BPJSKesehatan, in.BankName,
		in.BankAccountNumber, in.BankAccountName, in.BankCabang, employeeID)
	return err
}

func (h *handler) toggleStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	var body struct {
		IsActive *bool `json:"is_active"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.IsActive == nil {
		httpx.FieldError(w, map[string]string{"is_active": "Status wajib diisi."})
		return
	}
	existing, err := h.readEmployee(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE employees SET is_active = $1, updated_by = $2, updated_at = NOW() WHERE id = $3`,
		*body.IsActive, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal mengubah status karyawan.")
		return
	}
	if err := h.record(r, tx, "update", "employee", id,
		httpx.H{"is_active": existing.IsActive}, httpx.H{"is_active": *body.IsActive}); err != nil {
		h.fail(w, err, "Gagal mencatat audit karyawan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal mengubah status karyawan.")
		return
	}
	httpx.Data(w, httpx.H{"id": id, "is_active": *body.IsActive})
}

func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	existing, err := h.readEmployee(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}

	var contracts, payments, terminations int
	if err := h.deps.DB.QueryRowContext(r.Context(), `SELECT
			(SELECT COUNT(*) FROM employee_contracts WHERE employee_id = $1 AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM pay_records WHERE employee_id = $2 AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM employee_terminations WHERE employee_id = $3 AND deleted_at IS NULL)`,
		id, id, id).Scan(&contracts, &payments, &terminations); err != nil {
		h.fail(w, err, "Gagal memeriksa pemakaian karyawan.")
		return
	}
	if contracts > 0 || payments > 0 || terminations > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Karyawan masih punya kontrak, penggajian, atau terminasi. Nonaktifkan saja, jangan dihapus.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	now := "NOW()"
	if _, err := tx.ExecContext(r.Context(), `UPDATE employees SET deleted_at = `+now+
		`, is_active = FALSE, updated_by = $1, updated_at = NOW() WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal mengarsipkan karyawan.")
		return
	}
	for _, table := range []string{"employee_profiles", "employee_families", "employee_documents"} {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE `+table+` SET deleted_at = NOW() WHERE employee_id = $1 AND deleted_at IS NULL`, id); err != nil {
			h.fail(w, err, "Gagal mengarsipkan data turunan karyawan.")
			return
		}
	}
	if err := h.record(r, tx, "delete", "employee", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit karyawan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal mengarsipkan karyawan.")
		return
	}
	httpx.OK(w, "Karyawan diarsipkan.")
}
