package employee

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/httpx"
)

// Urutan kolom templat impor/ekspor. Kode referensi memakai kode, bukan label,
// supaya berkas tetap sah walau label di katalog diubah.
var importColumns = []string{
	"employee_code", "nip", "nik", "name", "gender", "place_of_birth", "date_of_birth",
	"religion", "marital_status", "phone", "email", "address",
	"work_base_code", "department_code", "position_code",
	"employment_status", "contract_type", "payroll_cycle", "start_date",
	"tenure_start_date", "ptkp", "bank_name", "bank_account_number", "bank_account_name",
	"bank_cabang", "bpjs_ketenagakerjaan", "bpjs_kesehatan", "npwp",
}

var requiredImportColumns = map[string]bool{
	"name": true, "work_base_code": true, "department_code": true,
	"position_code": true, "employment_status": true, "start_date": true,
}

type importLookups struct {
	workBases   map[string]int64
	departments map[string]int64
	positions   map[string]struct {
		ID         int64
		Department int64
	}
	references map[string]map[string]bool
	codeUsed   map[string]bool
	nikUsed    map[string]bool
	nipUsed    map[string]bool
}

func (h *handler) loadImportLookups(ctx context.Context) (*importLookups, error) {
	lookups := &importLookups{
		workBases:   map[string]int64{},
		departments: map[string]int64{},
		positions: map[string]struct {
			ID         int64
			Department int64
		}{},
		references: map[string]map[string]bool{},
		codeUsed:   map[string]bool{},
		nikUsed:    map[string]bool{},
		nipUsed:    map[string]bool{},
	}

	rows, err := h.deps.DB.QueryContext(ctx,
		`SELECT code, id FROM work_bases WHERE deleted_at IS NULL AND is_active = TRUE`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var id int64
		if err := rows.Scan(&code, &id); err != nil {
			rows.Close()
			return nil, err
		}
		lookups.workBases[strings.ToUpper(code)] = id
	}
	rows.Close()

	rows, err = h.deps.DB.QueryContext(ctx,
		`SELECT code, id FROM departments WHERE deleted_at IS NULL AND is_active = TRUE`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var id int64
		if err := rows.Scan(&code, &id); err != nil {
			rows.Close()
			return nil, err
		}
		lookups.departments[strings.ToUpper(code)] = id
	}
	rows.Close()

	rows, err = h.deps.DB.QueryContext(ctx,
		`SELECT code, id, department_id FROM positions WHERE deleted_at IS NULL AND is_active = TRUE`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var id, departmentID int64
		if err := rows.Scan(&code, &id, &departmentID); err != nil {
			rows.Close()
			return nil, err
		}
		lookups.positions[strings.ToUpper(code)] = struct {
			ID         int64
			Department int64
		}{ID: id, Department: departmentID}
	}
	rows.Close()

	for _, group := range referenceGroups {
		items := map[string]bool{}
		refRows, err := h.deps.DB.QueryContext(ctx,
			`SELECT code FROM reference_items
			 WHERE group_code = $1 AND is_active = TRUE AND deleted_at IS NULL`, group)
		if err != nil {
			return nil, err
		}
		for refRows.Next() {
			var code string
			if err := refRows.Scan(&code); err != nil {
				refRows.Close()
				return nil, err
			}
			items[code] = true
		}
		refRows.Close()
		lookups.references[group] = items
	}

	rows, err = h.deps.DB.QueryContext(ctx,
		`SELECT employee_code, COALESCE(nik,''), COALESCE(nip,'') FROM employees`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code, nik, nip string
		if err := rows.Scan(&code, &nik, &nip); err != nil {
			rows.Close()
			return nil, err
		}
		lookups.codeUsed[strings.ToUpper(code)] = true
		if nik != "" {
			lookups.nikUsed[nik] = true
		}
		if nip != "" {
			lookups.nipUsed[nip] = true
		}
	}
	rows.Close()
	return lookups, nil
}

func normalizeHeader(value string) string {
	value = strings.TrimPrefix(value, "\ufeff")
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "_")
	return value
}

// readImportCSV membaca berkas CSV menjadi daftar baris beserta nomor barisnya.
func readImportCSV(w http.ResponseWriter, r *http.Request) ([]string, []map[string]string, []int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		return nil, nil, nil, fmt.Errorf("Berkas terlalu besar atau bukan unggahan berkas.")
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("Berkas CSV wajib diunggah.")
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReader(file))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("Berkas CSV tidak dapat dibaca: %v", err)
	}
	if len(records) == 0 {
		return nil, nil, nil, fmt.Errorf("Berkas CSV kosong.")
	}
	if len(records) > 2001 {
		return nil, nil, nil, fmt.Errorf("Maksimal 2000 baris per impor.")
	}

	header := make([]string, 0, len(records[0]))
	index := map[string]int{}
	for position, raw := range records[0] {
		name := normalizeHeader(raw)
		if name == "" {
			continue
		}
		if _, duplicate := index[name]; duplicate {
			return nil, nil, nil, fmt.Errorf("Kolom %q muncul lebih dari sekali.", name)
		}
		index[name] = position
		header = append(header, name)
	}
	for required := range requiredImportColumns {
		if _, ok := index[required]; !ok {
			return nil, nil, nil, fmt.Errorf("Kolom wajib %q tidak ditemukan pada header.", required)
		}
	}
	for name := range index {
		known := false
		for _, column := range importColumns {
			if column == name {
				known = true
				break
			}
		}
		if !known {
			return nil, nil, nil, fmt.Errorf("Kolom %q tidak dikenal. Unduh templat terbaru.", name)
		}
	}

	rows := make([]map[string]string, 0, len(records)-1)
	lines := make([]int, 0, len(records)-1)
	for lineNumber, record := range records[1:] {
		values := map[string]string{}
		empty := true
		for name, position := range index {
			value := ""
			if position < len(record) {
				value = strings.TrimSpace(record[position])
			}
			values[name] = value
			if value != "" {
				empty = false
			}
		}
		if empty {
			continue
		}
		rows = append(rows, values)
		lines = append(lines, lineNumber+2)
	}
	if len(rows) == 0 {
		return nil, nil, nil, fmt.Errorf("Tidak ada baris data pada berkas.")
	}
	return header, rows, lines, nil
}

type importResultRow struct {
	Line    int               `json:"line"`
	Data    map[string]string `json:"data"`
	Status  string            `json:"status"`
	Errors  map[string]string `json:"errors,omitempty"`
	Code    string            `json:"employee_code,omitempty"`
	Emp     employeeInput     `json:"-"`
	Profile profileInput      `json:"-"`
	Place   placementInput    `json:"-"`
}

func (h *handler) validateImportRow(lookups *importLookups, values map[string]string) importResultRow {
	result := importResultRow{Data: values, Status: "ok", Errors: map[string]string{}}
	add := func(field, message string) {
		result.Errors[field] = message
		result.Status = "invalid"
	}

	name := strings.TrimSpace(values["name"])
	if name == "" {
		add("name", "Nama wajib diisi.")
	} else if len([]rune(name)) > 200 {
		add("name", "Nama maksimal 200 karakter.")
	}
	result.Emp.Name = name

	code := strings.ToUpper(strings.TrimSpace(values["employee_code"]))
	if code != "" {
		if !employeeCodePattern.MatchString(code) {
			add("employee_code", "Kode 2–50 karakter: huruf besar, angka, garis bawah, tanda hubung.")
		} else if lookups.codeUsed[code] {
			add("employee_code", "Kode sudah dipakai karyawan lain.")
		} else {
			lookups.codeUsed[code] = true
		}
		result.Emp.Code = code
	}

	nik := strings.TrimSpace(values["nik"])
	if nik != "" {
		if len(nik) != 16 || !digitsPattern.MatchString(nik) {
			add("nik", "NIK harus 16 digit angka.")
		} else if lookups.nikUsed[nik] {
			add("nik", "NIK sudah dipakai karyawan lain.")
		} else {
			lookups.nikUsed[nik] = true
			result.Emp.NIK = &nik
		}
	}
	nip := strings.TrimSpace(values["nip"])
	if nip != "" {
		if len([]rune(nip)) > 50 {
			add("nip", "NIP maksimal 50 karakter.")
		} else if lookups.nipUsed[nip] {
			add("nip", "NIP sudah dipakai karyawan lain.")
		} else {
			lookups.nipUsed[nip] = true
			result.Emp.NIP = &nip
		}
	}

	// Profil.
	if value := strings.ToUpper(strings.TrimSpace(values["gender"])); value != "" {
		if !lookups.references["gender"][value] {
			add("gender", "Jenis kelamin tidak dikenal.")
		} else {
			result.Profile.Gender = &value
		}
	}
	if value := strings.TrimSpace(values["place_of_birth"]); value != "" {
		result.Profile.PlaceOfBirth = &value
	}
	if value := strings.TrimSpace(values["date_of_birth"]); value != "" {
		if parsed, ok := parseDate(value); !ok {
			add("date_of_birth", "Tanggal lahir tidak valid (YYYY-MM-DD).")
		} else if parsed.After(today(h.deps.Cfg.Location())) {
			add("date_of_birth", "Tanggal lahir tidak boleh di masa depan.")
		} else {
			formatted := parsed.Format("2006-01-02")
			result.Profile.DateOfBirth = &formatted
		}
	}
	profileRefs := map[string]struct {
		group string
		field string
	}{
		"religion":       {"religion", "religion"},
		"marital_status": {"marital_status", "marital_status"},
		"ptkp":           {"ptkp", "ptkp"},
		"bank_name":      {"bank", "bank_name"},
	}
	for column, spec := range profileRefs {
		value := strings.TrimSpace(values[column])
		if value == "" {
			continue
		}
		if !lookups.references[spec.group][value] {
			add(spec.field, "Nilai tidak dikenal pada katalog referensi.")
			continue
		}
		switch column {
		case "religion":
			result.Profile.Religion = &value
		case "marital_status":
			result.Profile.MaritalStatus = &value
		case "ptkp":
			result.Profile.PTKP = &value
		case "bank_name":
			result.Profile.BankName = &value
		}
	}
	if value := strings.TrimSpace(values["phone"]); value != "" {
		result.Profile.Phone = &value
	}
	if value := strings.TrimSpace(values["email"]); value != "" {
		if !emailPattern.MatchString(value) {
			add("email", "Format email tidak valid.")
		} else {
			result.Profile.Email = &value
		}
	}
	if value := strings.TrimSpace(values["address"]); value != "" {
		result.Profile.Address = &value
	}
	if value := strings.TrimSpace(values["bank_account_number"]); value != "" {
		result.Profile.BankAccountNumber = &value
	}
	if value := strings.TrimSpace(values["bank_account_name"]); value != "" {
		result.Profile.BankAccountName = &value
	}
	if value := strings.TrimSpace(values["bank_cabang"]); value != "" {
		result.Profile.BankCabang = &value
	}
	if value := strings.TrimSpace(values["bpjs_ketenagakerjaan"]); value != "" {
		result.Profile.BPJSKetenagakerjaan = &value
	}
	if value := strings.TrimSpace(values["bpjs_kesehatan"]); value != "" {
		result.Profile.BPJSKesehatan = &value
	}
	if value := strings.TrimSpace(values["npwp"]); value != "" {
		result.Profile.NPWP = &value
		result.Profile.HasNPWP = true
	}

	// Penempatan.
	workBaseCode := strings.ToUpper(strings.TrimSpace(values["work_base_code"]))
	if workBaseCode == "" {
		add("work_base_code", "Kode work base wajib diisi.")
	} else if id, ok := lookups.workBases[workBaseCode]; !ok {
		add("work_base_code", "Kode work base tidak ditemukan atau nonaktif.")
	} else {
		result.Place.WorkBaseID = id
	}
	departmentCode := strings.ToUpper(strings.TrimSpace(values["department_code"]))
	departmentID := int64(0)
	if departmentCode == "" {
		add("department_code", "Kode bagian wajib diisi.")
	} else if id, ok := lookups.departments[departmentCode]; !ok {
		add("department_code", "Kode bagian tidak ditemukan atau nonaktif.")
	} else {
		departmentID = id
		result.Place.DepartmentID = id
	}
	positionCode := strings.ToUpper(strings.TrimSpace(values["position_code"]))
	if positionCode == "" {
		add("position_code", "Kode jabatan wajib diisi.")
	} else if position, ok := lookups.positions[positionCode]; !ok {
		add("position_code", "Kode jabatan tidak ditemukan atau nonaktif.")
	} else if departmentID > 0 && position.Department != departmentID {
		add("position_code", "Jabatan tidak berada di bagian yang dipilih.")
	} else {
		result.Place.PositionID = position.ID
	}

	status := strings.TrimSpace(values["employment_status"])
	if status == "" {
		add("employment_status", "Status kepegawaian wajib diisi.")
	} else if !lookups.references["employment_status"][status] {
		add("employment_status", "Status kepegawaian tidak dikenal.")
	} else {
		result.Place.EmploymentStatus = status
	}
	if contract := strings.TrimSpace(values["contract_type"]); contract != "" {
		if !lookups.references["contract_type"][contract] {
			add("contract_type", "Tipe kontrak tidak dikenal.")
		} else {
			result.Place.ContractType = &contract
		}
	} else if status == "contract" {
		add("contract_type", "Tipe kontrak wajib diisi untuk status Kontrak.")
	}
	if cycle := strings.TrimSpace(values["payroll_cycle"]); cycle != "" {
		if !lookups.references["payroll_cycle"][cycle] {
			add("payroll_cycle", "Siklus payroll tidak dikenal.")
		} else {
			result.Place.PayrollCycle = &cycle
		}
	}
	if start := strings.TrimSpace(values["start_date"]); start == "" {
		add("start_date", "Tanggal mulai wajib diisi.")
	} else if parsed, ok := parseDate(start); !ok {
		add("start_date", "Tanggal mulai tidak valid (YYYY-MM-DD).")
	} else {
		result.Place.StartDate = parsed.Format("2006-01-02")
	}
	if tenure := strings.TrimSpace(values["tenure_start_date"]); tenure != "" {
		if parsed, ok := parseDate(tenure); !ok {
			add("tenure_start_date", "Acuan masa kerja tidak valid (YYYY-MM-DD).")
		} else {
			formatted := parsed.Format("2006-01-02")
			result.Place.TenureStartDate = &formatted
		}
	}
	result.Place.ChangeReason = "initial"

	if result.Status == "invalid" {
		result.Errors = trimErrors(result.Errors)
	}
	return result
}

func trimErrors(errors map[string]string) map[string]string {
	if len(errors) == 0 {
		return nil
	}
	return errors
}

func (h *handler) importTemplate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="templat-impor-karyawan.csv"`)
	w.WriteHeader(http.StatusOK)
	writer := csv.NewWriter(w)
	_, _ = w.Write([]byte("\ufeff"))
	_ = writer.Write(importColumns)
	writer.Flush()
}

func (h *handler) importPreview(w http.ResponseWriter, r *http.Request) {
	_, rows, lines, err := readImportCSV(w, r)
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": err.Error()})
		return
	}
	lookups, err := h.loadImportLookups(r.Context())
	if err != nil {
		h.fail(w, err, "Gagal memuat data acuan impor.")
		return
	}
	results := make([]importResultRow, 0, len(rows))
	valid := 0
	for i, values := range rows {
		result := h.validateImportRow(lookups, values)
		result.Line = lines[i]
		if result.Status == "ok" {
			valid++
		}
		results = append(results, result)
	}
	httpx.Data(w, httpx.H{
		"rows": results,
		"summary": httpx.H{
			"total": len(results), "valid": valid, "invalid": len(results) - valid,
		},
	})
}

func (h *handler) importCommit(w http.ResponseWriter, r *http.Request) {
	_, rows, lines, err := readImportCSV(w, r)
	if err != nil {
		httpx.FieldError(w, map[string]string{"file": err.Error()})
		return
	}
	lookups, err := h.loadImportLookups(r.Context())
	if err != nil {
		h.fail(w, err, "Gagal memuat data acuan impor.")
		return
	}
	results := make([]importResultRow, 0, len(rows))
	invalid := 0
	for i, values := range rows {
		result := h.validateImportRow(lookups, values)
		result.Line = lines[i]
		if result.Status != "ok" {
			invalid++
		}
		results = append(results, result)
	}
	if invalid > 0 {
		httpx.JSON(w, http.StatusUnprocessableEntity, httpx.H{
			"error": httpx.H{
				"code":    "validation_error",
				"message": fmt.Sprintf("%d dari %d baris belum sah. Perbaiki berkas lalu unggah ulang.", invalid, len(results)),
				"fields":  httpx.H{},
				"rows":    results,
			},
		})
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	for i := range results {
		code := results[i].Emp.Code
		if code == "" {
			generated, err := nextEmployeeCode(tx, time.Now().In(h.deps.Cfg.Location()))
			if err != nil {
				h.fail(w, err, "Gagal membuat kode karyawan.")
				return
			}
			code = generated
			results[i].Emp.Code = code
		}
		var id int64
		err = tx.QueryRowContext(r.Context(), `INSERT INTO employees
			(uuid, employee_code, nip, nik, name, is_active, created_by, updated_by)
			VALUES (gen_random_uuid()::text, $1, $2, $3, $4, TRUE, $5, $6) RETURNING id`,
			code, results[i].Emp.NIP, results[i].Emp.NIK, results[i].Emp.Name,
			actorID(r), actorID(r)).Scan(&id)
		if err != nil {
			if field, ok := duplicateField(err); ok {
				httpx.FieldError(w, map[string]string{
					"rows": fmt.Sprintf("Baris %d: %s sudah dipakai.", results[i].Line, field),
				})
				return
			}
			h.fail(w, err, "Gagal menyimpan karyawan hasil impor.")
			return
		}
		if err := insertProfile(r.Context(), tx, id, results[i].Profile, actorID(r)); err != nil {
			h.fail(w, err, "Gagal menyimpan profil hasil impor.")
			return
		}
		if err := insertPlacement(r.Context(), tx, id, results[i].Place, actorID(r)); err != nil {
			h.fail(w, err, "Gagal menyimpan penempatan hasil impor.")
			return
		}
		if err := h.record(r, tx, "create", "employee", id, nil, httpx.H{
			"source": "import", "employee": results[i].Emp, "placement": results[i].Place,
		}); err != nil {
			h.fail(w, err, "Gagal mencatat audit impor.")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan hasil impor.")
		return
	}

	httpx.Data(w, httpx.H{
		"rows": results,
		"summary": httpx.H{
			"total": len(results), "created": len(results), "failed": 0,
		},
	})
}

/* ---------------------------------------------------------------- ekspor -- */

func (h *handler) export(w http.ResponseWriter, r *http.Request) {
	filters, fields := h.readListFilters(r)
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	args := []any{}
	if filters.hasBase {
		args = append(args, filters.workBaseID)
	}
	where := filters.where(&args)

	query := `SELECT e.employee_code, COALESCE(e.nip,''), COALESCE(e.nik,''), e.name,
			COALESCE(p.gender,''), COALESCE(p.place_of_birth,''),
			COALESCE(to_char(p.date_of_birth,'YYYY-MM-DD'),''),
			COALESCE(p.religion,''), COALESCE(p.marital_status,''), COALESCE(p.phone,''),
			COALESCE(p.email,''), COALESCE(p.address,''),
			COALESCE(wb.code,''), COALESCE(d.code,''), COALESCE(pos.code,''),
			COALESCE(w.employment_status,''), COALESCE(w.contract_type,''),
			COALESCE(w.payroll_cycle,''), to_char(w.start_date,'YYYY-MM-DD'),
			COALESCE(to_char(w.tenure_start_date,'YYYY-MM-DD'),''),
			COALESCE(p.ptkp,''), COALESCE(p.bank_name,''), COALESCE(p.bank_account_number,''),
			COALESCE(p.bank_account_name,''), COALESCE(p.bank_cabang,''),
			COALESCE(p.bpjs_ketenagakerjaan,''), COALESCE(p.bpjs_kesehatan,''), COALESCE(p.npwp,'')
		FROM employees e
		JOIN employee_work_histories w ON w.id = (
			SELECT w2.id FROM employee_work_histories w2
			WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL%WORK_BASE_FILTER%
			ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC LIMIT 1)
		LEFT JOIN work_bases wb ON wb.id = w.work_base_id
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions pos ON pos.id = w.position_id
		LEFT JOIN employee_profiles p ON p.employee_id = e.id AND p.deleted_at IS NULL
		WHERE ` + where + ` ORDER BY e.name, e.id LIMIT 5000`
	if filters.hasBase {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", " AND w2.work_base_id = $1", 1)
	} else {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", "", 1)
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat data ekspor.")
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="karyawan-%s.csv"`, time.Now().In(h.deps.Cfg.Location()).Format("20060102")))
	writer := csv.NewWriter(w)
	_, _ = w.Write([]byte("\ufeff"))
	_ = writer.Write(importColumns)
	record := make([]string, len(importColumns))
	for rows.Next() {
		var values [28]string
		dest := make([]any, 0, len(values))
		for i := range values {
			dest = append(dest, &values[i])
		}
		if err := rows.Scan(dest...); err != nil {
			h.fail(w, err, "Gagal membaca data ekspor.")
			return
		}
		copy(record, values[:])
		_ = writer.Write(record)
	}
	writer.Flush()
}
