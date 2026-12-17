package employee

import (
	"context"
	"database/sql"
	"errors"

	"github.com/hris-majalengka/api/internal/httpx"
)

const profileSelect = `SELECT gender, place_of_birth,
		DATE_FORMAT(date_of_birth, '%Y-%m-%d'), religion, blood_type, marital_status,
		address, postal_code, phone, email, npwp, has_npwp, ptkp,
		bpjs_ketenagakerjaan, bpjs_kesehatan, bank_name, bank_account_number,
		bank_account_name, bank_cabang
	FROM employee_profiles WHERE employee_id = ? AND deleted_at IS NULL`

func (h *handler) readProfileInput(ctx context.Context, employeeID int64) (profileInput, error) {
	var in profileInput
	var gender, place, dob, religion, blood, marital sql.NullString
	var address, postal, phone, email, npwp, ptkp sql.NullString
	var bpjsTK, bpjsKes, bankName, bankAccount, bankOwner, bankBranch sql.NullString
	var hasNPWP bool
	err := h.deps.DB.QueryRowContext(ctx, profileSelect, employeeID).Scan(
		&gender, &place, &dob, &religion, &blood, &marital,
		&address, &postal, &phone, &email, &npwp, &hasNPWP, &ptkp,
		&bpjsTK, &bpjsKes, &bankName, &bankAccount, &bankOwner, &bankBranch)
	if errors.Is(err, sql.ErrNoRows) {
		return in, nil
	}
	if err != nil {
		return in, err
	}
	in.Gender = stringPtr(gender)
	in.PlaceOfBirth = stringPtr(place)
	in.DateOfBirth = stringPtr(dob)
	in.Religion = stringPtr(religion)
	in.BloodType = stringPtr(blood)
	in.MaritalStatus = stringPtr(marital)
	in.Address = stringPtr(address)
	in.PostalCode = stringPtr(postal)
	in.Phone = stringPtr(phone)
	in.Email = stringPtr(email)
	in.NPWP = stringPtr(npwp)
	in.HasNPWP = hasNPWP
	in.PTKP = stringPtr(ptkp)
	in.BPJSKetenagakerjaan = stringPtr(bpjsTK)
	in.BPJSKesehatan = stringPtr(bpjsKes)
	in.BankName = stringPtr(bankName)
	in.BankAccountNumber = stringPtr(bankAccount)
	in.BankAccountName = stringPtr(bankOwner)
	in.BankCabang = stringPtr(bankBranch)
	return in, nil
}

func (h *handler) readProfile(ctx context.Context, employeeID int64) (httpx.H, error) {
	in, err := h.readProfileInput(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	return httpx.H{
		"gender":               ptrValue(in.Gender),
		"place_of_birth":       ptrValue(in.PlaceOfBirth),
		"date_of_birth":        ptrValue(in.DateOfBirth),
		"religion":             ptrValue(in.Religion),
		"blood_type":           ptrValue(in.BloodType),
		"marital_status":       ptrValue(in.MaritalStatus),
		"address":              ptrValue(in.Address),
		"postal_code":          ptrValue(in.PostalCode),
		"phone":                ptrValue(in.Phone),
		"email":                ptrValue(in.Email),
		"npwp":                 ptrValue(in.NPWP),
		"has_npwp":             in.HasNPWP,
		"ptkp":                 ptrValue(in.PTKP),
		"bpjs_ketenagakerjaan": ptrValue(in.BPJSKetenagakerjaan),
		"bpjs_kesehatan":       ptrValue(in.BPJSKesehatan),
		"bank_name":            ptrValue(in.BankName),
		"bank_account_number":  ptrValue(in.BankAccountNumber),
		"bank_account_name":    ptrValue(in.BankAccountName),
		"bank_cabang":          ptrValue(in.BankCabang),
	}, nil
}

func ptrValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
