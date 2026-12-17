# Verifikasi end-to-end Modul Data Master (organisasi + referensi).
# Memakai cookie sesi bertanda tangan seperti iam-smoke.ps1.
$ErrorActionPreference = 'Stop'

$envFile = Get-Content (Join-Path $PSScriptRoot '..\..\api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
$port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
if (-not $port) { $port = '8091' }
$base = "http://127.0.0.1:$port"

function New-Session([int]$userID) {
  $exp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds() + 1800
  $payload = "v1|$userID|$exp"
  $bytes = [System.Text.Encoding]::UTF8.GetBytes($payload)
  $hmac = [System.Security.Cryptography.HMACSHA256]::new([System.Text.Encoding]::UTF8.GetBytes($secret))
  $enc = { param($b) [Convert]::ToBase64String($b).TrimEnd('=').Replace('+', '-').Replace('/', '_') }
  return (& $enc $bytes) + '.' + (& $enc $hmac.ComputeHash($bytes))
}

function Api([int]$userID, [string]$method, [string]$path, $body = $null) {
  $params = @{
    Uri                = "$base$path"
    Method             = $method
    Headers            = @{ Cookie = "hris_session=$(New-Session $userID)" }
    ContentType        = 'application/json'
    SkipHttpErrorCheck = $true
  }
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 10 -Compress) }
  $resp = Invoke-WebRequest @params
  $parsed = $null
  if ($resp.Content) {
    try { $parsed = $resp.Content | ConvertFrom-Json } catch { $parsed = $null }
  }
  return [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

$pass = 0
$fail = 0
function Check($label, $condition, $detail = '') {
  if ($condition) { $script:pass++; Write-Host ("  OK   {0}" -f $label) }
  else { $script:fail++; Write-Host ("  GAGAL {0} {1}" -f $label, $detail) -ForegroundColor Red }
}

$stamp = Get-Date -Format 'HHmmss'
$created = @{ workBase = $null; department = $null; child = $null; position = $null; grade = $null; reference = $null }

Write-Host "`n== Katalog & daftar awal =="
$wbList = Api 1 GET '/api/v1/core/organization/work-bases?per_page=100'
Check 'daftar work base 200' ($wbList.Status -eq 200) "status $($wbList.Status)"
Check 'minimal satu work base' ($wbList.Body.meta.total -ge 1) "total $($wbList.Body.meta.total)"

$deptList = Api 1 GET '/api/v1/core/organization/departments'
Check 'daftar bagian 200' ($deptList.Status -eq 200) "status $($deptList.Status)"
Check '10 bagian lama utuh' ($deptList.Body.data.Count -ge 10) "dapat $($deptList.Body.data.Count)"

$posList = Api 1 GET '/api/v1/core/organization/positions?per_page=100'
Check 'daftar jabatan 200' ($posList.Status -eq 200) "status $($posList.Status)"
Check '38 jabatan lama utuh' ($posList.Body.meta.total -ge 38) "total $($posList.Body.meta.total)"

$groups = Api 1 GET '/api/v1/core/reference-groups'
Check 'minimal 14 grup referensi' ($groups.Body.data.Count -ge 14) "dapat $($groups.Body.data.Count)"

$refList = Api 1 GET '/api/v1/core/references?group=employment_status'
Check 'referensi status kepegawaian' ($refList.Status -eq 200 -and $refList.Body.data.Count -ge 4) "status $($refList.Status) item $($refList.Body.data.Count)"
Check 'contract_end ada di status kepegawaian' (
  $null -ne ($refList.Body.data | Where-Object code -eq 'contract_end')
) "item $($refList.Body.data.code -join ',')"

$gender = Api 1 GET '/api/v1/core/references?group=gender'
Check 'referensi gender L/P' ($gender.Body.data.Count -eq 2) "dapat $($gender.Body.data.Count)"
$bank = Api 1 GET '/api/v1/core/references?group=bank'
Check 'referensi bank 7 item' ($bank.Body.data.Count -eq 7) "dapat $($bank.Body.data.Count)"
$ptkp = Api 1 GET '/api/v1/core/references?group=ptkp'
Check 'referensi PTKP 5 item' ($ptkp.Body.data.Count -eq 5) "dapat $($ptkp.Body.data.Count)"

Write-Host "`n== Work base & titik absen =="
$wb = Api 1 POST '/api/v1/core/organization/work-bases' @{
  code = "WB-$stamp"; name = "Uji Work Base $stamp"; type = 'office'
  timezone = 'Asia/Jakarta'; is_primary = $false; is_active = $true; sort_order = 99
}
Check 'buat work base 201' ($wb.Status -eq 201) "status $($wb.Status) $($wb.Body.error.message)"
if ($wb.Status -eq 201) { $created.workBase = $wb.Body.data.id }
Check 'kode work base tersimpan' ($wb.Body.data.code -eq "WB-$stamp")
Check 'work base baru bukan primary' (-not $wb.Body.data.is_primary)

$point = Api 1 POST "/api/v1/core/organization/work-bases/$($created.workBase)/points" @{
  name = 'Gerbang Uji'; latitude = -6.8366; longitude = 108.2274
  radius_meters = 120; is_primary = $true; is_active = $true
}
Check 'buat titik absen 201' ($point.Status -eq 201) "status $($point.Status) $($point.Body.error.message)"
$pointID = $point.Body.data.id

$badPoint = Api 1 POST "/api/v1/core/organization/work-bases/$($created.workBase)/points" @{
  name = 'Tanpa Bujur'; latitude = -6.8; radius_meters = 100
}
Check 'lintang tanpa bujur 422' ($badPoint.Status -eq 422) "status $($badPoint.Status)"

$pointUpdate = Api 1 PUT "/api/v1/core/organization/work-bases/$($created.workBase)/points/$pointID" @{
  radius_meters = 150; is_active = $true
}
Check 'ubah titik absen 200' ($pointUpdate.Status -eq 200 -and $pointUpdate.Body.data.radius_meters -eq 150) "status $($pointUpdate.Status)"

$wbUpdate = Api 1 PUT "/api/v1/core/organization/work-bases/$($created.workBase)" @{ name = "Uji Diubah $stamp" }
Check 'ubah work base 200' ($wbUpdate.Status -eq 200 -and $wbUpdate.Body.data.name -eq "Uji Diubah $stamp") "status $($wbUpdate.Status)"

$wbCode = Api 1 PUT "/api/v1/core/organization/work-bases/$($created.workBase)" @{ code = 'DIUBAH' }
Check 'kode work base immutable 422' ($wbCode.Status -eq 422) "status $($wbCode.Status)"

$pointDelete = Api 1 DELETE "/api/v1/core/organization/work-bases/$($created.workBase)/points/$pointID"
Check 'hapus titik absen 200' ($pointDelete.Status -eq 200) "status $($pointDelete.Status)"

$wbDelete = Api 1 DELETE "/api/v1/core/organization/work-bases/$($created.workBase)"
Check 'hapus work base 200' ($wbDelete.Status -eq 200) "status $($wbDelete.Status)"
$created.workBase = $null

Write-Host "`n== Bagian berhierarki =="
$root = Api 1 POST '/api/v1/core/organization/departments' @{
  parent_id = $null; code = "DPT-$stamp"; name = "Uji Root $stamp"; sort_order = 99; is_active = $true
}
Check 'buat bagian akar 201' ($root.Status -eq 201) "status $($root.Status) $($root.Body.error.message)"
if ($root.Status -eq 201) { $created.department = $root.Body.data.id }
Check 'path akar /id/' ($root.Body.data.path -eq "/$($created.department)/") "path $($root.Body.data.path)"

$child = Api 1 POST '/api/v1/core/organization/departments' @{
  parent_id = $created.department; code = "DPC-$stamp"; name = "Uji Anak $stamp"; sort_order = 99; is_active = $true
}
Check 'buat bagian anak 201' ($child.Status -eq 201) "status $($child.Status) $($child.Body.error.message)"
if ($child.Status -eq 201) { $created.child = $child.Body.data.id }
Check 'level anak 2' ($child.Body.data.level -eq 2) "level $($child.Body.data.level)"
Check 'path anak memuat induk' ($child.Body.data.path -eq "/$($created.department)/$($created.child)/") "path $($child.Body.data.path)"

$cycle = Api 1 PUT "/api/v1/core/organization/departments/$($created.department)" @{ parent_id = $created.child }
Check 'siklus bagian ditolak 422' ($cycle.Status -eq 422) "status $($cycle.Status)"

$deleteRoot = Api 1 DELETE "/api/v1/core/organization/departments/$($created.department)"
Check 'hapus induk berisi anak 409' ($deleteRoot.Status -eq 409) "status $($deleteRoot.Status)"
Check 'kode konflik in_use' ($deleteRoot.Body.error.code -eq 'in_use') "code $($deleteRoot.Body.error.code)"

$deleteChild = Api 1 DELETE "/api/v1/core/organization/departments/$($created.child)"
Check 'hapus anak 200' ($deleteChild.Status -eq 200) "status $($deleteChild.Status)"
$deleteRoot2 = Api 1 DELETE "/api/v1/core/organization/departments/$($created.department)"
Check 'hapus akar 200' ($deleteRoot2.Status -eq 200) "status $($deleteRoot2.Status)"
$created.department = $null
$created.child = $null

Write-Host "`n== Golongan gaji & jabatan =="
$grade = Api 1 POST '/api/v1/core/organization/salary-grades' @{
  code = "SG-$stamp"; name = "Golongan Uji $stamp"; min_salary = 3000000; max_salary = 4500000
  sort_order = 99; is_active = $true
}
Check 'buat golongan gaji 201' ($grade.Status -eq 201) "status $($grade.Status) $($grade.Body.error.message)"
if ($grade.Status -eq 201) { $created.grade = $grade.Body.data.id }

$badGrade = Api 1 POST '/api/v1/core/organization/salary-grades' @{
  code = "SGX-$stamp"; name = "Golongan Salah"; min_salary = 5000000; max_salary = 4000000
}
Check 'rentang gaji terbalik 422' ($badGrade.Status -eq 422) "status $($badGrade.Status)"

$position = Api 1 POST '/api/v1/core/organization/positions' @{
  department_id = 1; code = "POS-$stamp"; name = "Jabatan Uji $stamp"
  salary_grade_id = $created.grade; max_incumbents = 1; sort_order = 99; is_active = $true
}
Check 'buat jabatan 201' ($position.Status -eq 201) "status $($position.Status) $($position.Body.error.message)"
if ($position.Status -eq 201) { $created.position = $position.Body.data.id }
Check 'jabatan memuat golongan' ($position.Body.data.salary_grade_id -eq $created.grade)

$immutable = Api 1 PUT "/api/v1/core/organization/positions/$($created.position)" @{ department_id = 2 }
Check 'pindah bagian jabatan 409' ($immutable.Status -eq 409) "status $($immutable.Status)"
Check 'kode immutable_field' ($immutable.Body.error.code -eq 'immutable_field') "code $($immutable.Body.error.code)"

$deleteGrade = Api 1 DELETE "/api/v1/core/organization/salary-grades/$($created.grade)"
Check 'hapus golongan yang dipakai 409' ($deleteGrade.Status -eq 409) "status $($deleteGrade.Status)"
Check 'kode konflik in_use (golongan)' ($deleteGrade.Body.error.code -eq 'in_use') "code $($deleteGrade.Body.error.code)"

$deletePosition = Api 1 DELETE "/api/v1/core/organization/positions/$($created.position)"
Check 'hapus jabatan 200' ($deletePosition.Status -eq 200) "status $($deletePosition.Status)"
$deleteGrade2 = Api 1 DELETE "/api/v1/core/organization/salary-grades/$($created.grade)"
Check 'hapus golongan 200' ($deleteGrade2.Status -eq 200) "status $($deleteGrade2.Status)"
$created.position = $null
$created.grade = $null

Write-Host "`n== Referensi =="
$reference = Api 1 POST '/api/v1/core/references' @{
  group_code = 'employment_status'; code = "ref_$stamp"; label = "Uji Referensi $stamp"
  color = 'info'; sort_order = 99; is_active = $true
}
Check 'buat referensi 201' ($reference.Status -eq 201) "status $($reference.Status) $($reference.Body.error.message)"
if ($reference.Status -eq 201) { $created.reference = $reference.Body.data.id }

$referenceUpdate = Api 1 PUT "/api/v1/core/references/$($created.reference)" @{ label = "Uji Diubah $stamp"; color = 'success' }
Check 'ubah referensi 200' ($referenceUpdate.Status -eq 200 -and $referenceUpdate.Body.data.color -eq 'success') "status $($referenceUpdate.Status)"

$deleteUsed = Api 1 DELETE '/api/v1/core/references/1'
Check 'hapus referensi yang dipakai 409' ($deleteUsed.Status -eq 409) "status $($deleteUsed.Status)"
Check 'kode konflik in_use (referensi)' ($deleteUsed.Body.error.code -eq 'in_use') "code $($deleteUsed.Body.error.code)"

$referenceDelete = Api 1 DELETE "/api/v1/core/references/$($created.reference)"
Check 'hapus referensi 200' ($referenceDelete.Status -eq 200) "status $($referenceDelete.Status)"
$created.reference = $null

Write-Host "`n== Izin =="
$managementGet = Api 7 GET '/api/v1/core/organization/departments'
Check 'management boleh membaca 200' ($managementGet.Status -eq 200) "status $($managementGet.Status)"
$managementPost = Api 7 POST '/api/v1/core/organization/departments' @{ code = "NO-$stamp"; name = 'Tidak Boleh' }
Check 'management tidak boleh membuat 403' ($managementPost.Status -eq 403) "status $($managementPost.Status)"
$auditorGet = Api 5 GET '/api/v1/core/organization/departments'
Check 'auditor ditolak di core 403' ($auditorGet.Status -eq 403) "status $($auditorGet.Status)"

Write-Host "`n== Data lama masih utuh =="
$wbAfter = Api 1 GET '/api/v1/core/organization/work-bases?per_page=100'
Check 'work base aktif minimal 1' ($wbAfter.Body.meta.total -ge 1) "total $($wbAfter.Body.meta.total)"
$deptAfter = Api 1 GET '/api/v1/core/organization/departments'
Check '10 bagian lama masih ada' ($deptAfter.Body.data.Count -ge 10) "dapat $($deptAfter.Body.data.Count)"
$posAfter = Api 1 GET '/api/v1/core/organization/positions?per_page=100'
Check '38 jabatan lama masih ada' ($posAfter.Body.meta.total -ge 38) "total $($posAfter.Body.meta.total)"
$refAfter = Api 1 GET '/api/v1/core/references?group=employment_status'
Check 'referensi lama masih ada' ($refAfter.Body.data.Count -ge 4) "dapat $($refAfter.Body.data.Count)"

Write-Host "`n== Ringkasan =="
Write-Host ("  lulus: {0}  gagal: {1}" -f $pass, $fail)
if ($fail -gt 0) { exit 1 }
Write-Host "`nSMOKE DATA MASTER LOLOS"
