# Verifikasi end-to-end modul Karyawan — item 2 (Pengelolaan Karyawan).
#
# Membuat bagian, jabatan, dan satu karyawan uji lewat API, lalu menguji:
# daftar manajemen, pergerakan, pengangkatan + kontrak, pengakhiran,
# pembatalan pengakhiran, rekrut ulang, serta koreksi/hapus periode.
#
# Data uji tidak bisa dihapus lewat API (kontrak/pengakhiran menahan arsip),
# jadi bersihkan manual dari database setelah skrip selesai memakai kode
# karyawan/bagian/jabatan yang dicetak di akhir.
param(
  [string]$Base = ''
)
$ErrorActionPreference = 'Stop'

$envFile = Get-Content (Join-Path $PSScriptRoot '..\..\api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
if (-not $Base) {
  $port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
  if (-not $port) { $port = '8070' }
  $Base = "http://127.0.0.1:$port"
}
$base = $Base.TrimEnd('/')
$stamp = Get-Date -Format 'HHmmssfff'

function New-Session([int]$userID) {
  $exp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds() + 1800
  $payload = "v1|$userID|$exp"
  $bytes = [System.Text.Encoding]::UTF8.GetBytes($payload)
  $hmac = [System.Security.Cryptography.HMACSHA256]::new([System.Text.Encoding]::UTF8.GetBytes($secret))
  $enc = { param($b) [Convert]::ToBase64String($b).TrimEnd('=').Replace('+', '-').Replace('/', '_') }
  return (& $enc $bytes) + '.' + (& $enc $hmac.ComputeHash($bytes))
}

function Api([string]$method, [string]$path, $body = $null, [int]$userID = 1, [switch]$NoAuth) {
  $params = @{
    Uri = "$base$path"; Method = $method
    ContentType = 'application/json'; SkipHttpErrorCheck = $true
  }
  if (-not $NoAuth) { $params.Headers = @{ Cookie = "hris_session=$(New-Session $userID)" } }
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 12 -Compress) }
  $resp = Invoke-WebRequest @params
  $parsed = $null
  if ($resp.Content) { try { $parsed = $resp.Content | ConvertFrom-Json } catch { $parsed = $resp.Content } }
  [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

$pass = 0; $fail = 0
function Check($label, $condition, $detail = '') {
  if ($condition) { $script:pass++; Write-Host "  OK   $label" }
  else { $script:fail++; Write-Host "  GAGAL $label $detail" -ForegroundColor Red }
}

Write-Host "`n== Izin & validasi dasar =="
$r = Api GET '/api/v1/core/employees/management?work_base_id=1' $null 1 -NoAuth
Check 'tanpa sesi ditolak 401' ($r.Status -eq 401) "status=$($r.Status)"
$r = Api GET '/api/v1/core/employees/management'
Check 'tanpa work_base_id ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"

Write-Host "`n== Siapkan data uji =="
$r = Api POST '/api/v1/core/organization/departments' @{ code = "UD$stamp"; name = "Bagian Uji $stamp"; is_active = $true }
Check 'buat bagian uji 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
if ($r.Status -ne 201) { exit 1 }
$deptID = $r.Body.data.id
$r = Api POST '/api/v1/core/organization/positions' @{ department_id = $deptID; code = "UP$stamp"; name = "Jabatan Uji $stamp"; is_active = $true }
Check 'buat jabatan uji 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
if ($r.Status -ne 201) { exit 1 }
$posID = $r.Body.data.id

$code = "UJI$stamp"
$nik = '32' + (Get-Date -Format 'yyyyMMddHHmmssfff').Substring(0, 12) + '00'
$nik = $nik.Substring(0, 16)
$r = Api POST '/api/v1/core/employees' @{
  employee = @{ employee_code = $code; nip = "NIP$stamp"; nik = $nik; name = "UJI PENGELOLAAN $stamp" }
  profile = @{ gender = 'L'; date_of_birth = '1990-01-02' }
  placement = @{
    work_base_id = 1; department_id = $deptID; position_id = $posID
    employment_status = 'contract'; contract_type = 'pkwt'; payroll_cycle = 'monthly'
    start_date = '2026-01-01'
  }
  families = @()
}
Check 'buat karyawan uji 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
if ($r.Status -ne 201) { exit 1 }
$empID = $r.Body.data.id

Write-Host "`n== Daftar manajemen =="
$r = Api GET "/api/v1/core/employees/management?work_base_id=1&search=$code"
Check 'daftar manajemen 200' ($r.Status -eq 200) "status=$($r.Status)"
Check 'karyawan uji ditemukan' ($r.Body.data.Count -eq 1 -and $r.Body.data[0].employee_code -eq $code)
Check 'tipe kontrak terbaca' ($r.Body.data[0].contract_type_label -eq 'PKWT')
$r = Api GET '/api/v1/core/employees/management?work_base_id=1&sort=employment_status_label&direction=asc'
Check 'urut status kepegawaian di server' ($r.Status -eq 200) "status=$($r.Status)"
$r = Api GET '/api/v1/core/dashboard'
Check 'dashboard tetap 200' ($r.Status -eq 200) "status=$($r.Status)"

Write-Host "`n== Pergerakan =="
$r = Api POST "/api/v1/core/employees/$empID/movements" @{
  change_reason = 'promotion'; effective_date = '2026-06-01'
  department_id = $deptID; position_id = $posID; notes = 'promosi uji'
}
Check 'promosi 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$r = Api GET "/api/v1/core/employees/$empID/work-histories"
Check 'pergerakan membuat periode baru' ($r.Body.data.Count -eq 2 -and $r.Body.data[0].start_date -eq '2026-06-01')
Check 'periode lama ditutup sehari sebelum' ($r.Body.data[1].end_date -eq '2026-05-31')
Check 'tenure diteruskan' ($r.Body.data[0].tenure_start_date -eq '2026-01-01')
$r = Api POST "/api/v1/core/employees/$empID/movements" @{
  change_reason = 'promotion'; effective_date = '2026-06-01'; department_id = $deptID
}
Check 'tanggal berlaku sama dengan mulai ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api POST "/api/v1/core/employees/$empID/movements" @{
  change_reason = 'appointment'; effective_date = '2026-09-01'; employment_status = 'permanent'
}
Check 'pengangkatan tanpa tipe kontrak ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api POST "/api/v1/core/employees/$empID/movements" @{
  change_reason = 'appointment'; effective_date = '2026-09-01'
  employment_status = 'permanent'; contract_type = 'pkwtt'
}
Check 'pengangkatan dengan pasangan 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$r = Api GET "/api/v1/core/employees/management?work_base_id=1&search=$code"
Check 'kontrak baru aktif PKWTT' ($null -ne $r.Body.data[0].contract -and $r.Body.data[0].contract.contract_type -eq 'pkwtt' -and $r.Body.data[0].contract.status -eq 'active')

Write-Host "`n== Pengakhiran & pembatalan =="
$r = Api POST "/api/v1/core/employees/$empID/terminations" @{
  termination_type = 'resign'; termination_date = '2026-12-01'; effective_date = '2026-12-15'
  reason = 'uji resign'; settlement_amount = 1500000; clearance_asset = $true; is_eligible_for_rehire = $true
}
Check 'pengakhiran 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
if ($r.Status -ne 201) { exit 1 }
$terminationID = $r.Body.data.id
$r = Api GET "/api/v1/core/employees/$empID"
Check 'karyawan menjadi nonaktif' ($r.Body.data.is_active -eq $false)
Check 'status periode menjadi jenis pengakhiran' ($r.Body.data.placement.employment_status -eq 'resign')
$r = Api GET "/api/v1/core/employees/$empID/work-histories"
Check 'actual_end = tanggal efektif' ($r.Body.data[0].actual_end -eq '2026-12-15')
Check 'end_date = akhir bulan (tanpa pay_period)' ($r.Body.data[0].end_date -eq '2026-12-31')
$r = Api GET "/api/v1/core/employees/$empID/terminations"
Check 'pengakhiran tersimpan approved' ($r.Body.data.Count -eq 1 -and $r.Body.data[0].approval_status -eq 'approved')
$r = Api GET "/api/v1/core/employees/management?work_base_id=1&search=$code"
Check 'daftar menampilkan status keluar' ($null -ne $r.Body.data[0].termination -and $r.Body.data[0].termination.termination_type -eq 'resign')
Check 'kontrak ditandai terminated' ($r.Body.data[0].contract.status -eq 'terminated')
$r = Api POST "/api/v1/core/employees/$empID/terminations" @{
  termination_type = 'resign'; termination_date = '2026-12-01'; effective_date = '2026-12-15'; reason = 'dua'
}
Check 'pengakhiran kedua ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api DELETE "/api/v1/core/employee-terminations/$terminationID"
Check 'batal pengakhiran 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
$r = Api GET "/api/v1/core/employees/$empID"
Check 'karyawan aktif kembali' ($r.Body.data.is_active -eq $true)
Check 'status periode dipulihkan' ($r.Body.data.placement.employment_status -eq 'permanent')
$r = Api GET "/api/v1/core/employees/$empID/work-histories"
Check 'periode terakhir dibuka kembali' ($null -eq $r.Body.data[0].end_date -and $null -eq $r.Body.data[0].actual_end)
$r = Api GET "/api/v1/core/employees/management?work_base_id=1&search=$code"
Check 'kontrak kembali active' ($r.Body.data[0].contract.status -eq 'active')

Write-Host "`n== Pengakhiran ulang & rekrut ulang =="
$r = Api POST "/api/v1/core/employees/$empID/terminations" @{
  termination_type = 'resign'; termination_date = '2026-12-01'; effective_date = '2026-12-20'; reason = 'uji resign 2'
}
Check 'pengakhiran ulang 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$r = Api POST "/api/v1/core/employees/$empID/rehire" @{
  start_date = '2027-02-01'; work_base_id = 1; department_id = $deptID; position_id = $posID
  employment_status = 'contract'; contract_type = 'pkwt'; contract_duration_months = 12
}
Check 'rekrut ulang 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$r = Api GET "/api/v1/core/employees/$empID/work-histories"
Check 'periode rehire dibuat' ($r.Body.data[0].change_reason -eq 'rehire' -and $r.Body.data[0].start_date -eq '2027-02-01')
Check 'tenure direset ke tanggal mulai baru' ($r.Body.data[0].tenure_start_date -eq '2027-02-01')
$r = Api GET "/api/v1/core/employees/management?work_base_id=1&search=$code"
Check 'karyawan aktif, tanpa status keluar' ($r.Body.data[0].is_active -eq $true -and $null -eq $r.Body.data[0].termination)
Check 'kontrak rehire berlaku' ($r.Body.data[0].contract.status -eq 'active' -and $r.Body.data[0].contract.end_date -eq '2028-02-01')
$r = Api POST "/api/v1/core/employees/$empID/rehire" @{
  start_date = '2028-03-01'; work_base_id = 1; department_id = $deptID; position_id = $posID
  employment_status = 'contract'; contract_type = 'pkwt'; contract_duration_months = 12
}
Check 'rekrut ulang karyawan aktif ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api GET "/api/v1/core/employees/$empID/work-histories"
$historyID = $r.Body.data[0].id

Write-Host "`n== Koreksi & hapus periode =="
$r = Api PUT "/api/v1/core/employees/$empID/work-histories/$historyID" @{ notes = 'catatan koreksi' }
Check 'koreksi catatan 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
$r = Api PUT "/api/v1/core/employees/$empID/work-histories/$historyID" @{ notes = 'catatan koreksi' }
Check 'koreksi tanpa perubahan ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api PUT "/api/v1/core/employees/$empID/work-histories/$historyID" @{ start_date = '2027-02-02' }
Check 'koreksi tanggal periode berkontrak ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api DELETE "/api/v1/core/employees/$empID/work-histories/$historyID"
Check 'hapus periode berjalan ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"

Write-Host "`nHasil: $pass OK, $fail GAGAL"
Write-Host "Data uji: employee=$empID code=$code dept=$deptID position=$posID"
if ($fail -gt 0) { exit 1 }
