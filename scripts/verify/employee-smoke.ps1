# Verifikasi end-to-end modul Karyawan — item 1 (Daftar Karyawan).
#
# Memakai cookie sesi bertanda tangan seperti smoke modul lain, jadi tidak perlu
# kata sandi. Membuat satu karyawan uji + satu karyawan hasil impor, lalu
# mengarsipkannya di akhir. Data lama tidak diubah.
$ErrorActionPreference = 'Stop'

$envFile = Get-Content (Join-Path $PSScriptRoot '..\..\api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
$port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
if (-not $port) { $port = '8070' }
$base = "http://127.0.0.1:$port"
$stamp = Get-Date -Format 'HHmmss'

function New-Session([int]$userID) {
  $exp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds() + 1800
  $payload = "v1|$userID|$exp"
  $bytes = [System.Text.Encoding]::UTF8.GetBytes($payload)
  $hmac = [System.Security.Cryptography.HMACSHA256]::new([System.Text.Encoding]::UTF8.GetBytes($secret))
  $enc = { param($b) [Convert]::ToBase64String($b).TrimEnd('=').Replace('+', '-').Replace('/', '_') }
  return (& $enc $bytes) + '.' + (& $enc $hmac.ComputeHash($bytes))
}

function Api([string]$method, [string]$path, $body = $null, [int]$userID = 1) {
  $params = @{
    Uri = "$base$path"; Method = $method
    Headers = @{ Cookie = "hris_session=$(New-Session $userID)" }
    ContentType = 'application/json'; SkipHttpErrorCheck = $true
  }
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 12 -Compress) }
  $resp = Invoke-WebRequest @params
  $parsed = $null
  if ($resp.Content) { try { $parsed = $resp.Content | ConvertFrom-Json } catch { $parsed = $resp.Content } }
  [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

function Upload([string]$path, [string]$filePath, [hashtable]$fields, [int]$userID = 1) {
  $form = @{}
  foreach ($key in $fields.Keys) { $form[$key] = $fields[$key] }
  $form['file'] = Get-Item $filePath
  $resp = Invoke-WebRequest -Uri "$base$path" -Method POST -Headers @{ Cookie = "hris_session=$(New-Session $userID)" } -Form $form -SkipHttpErrorCheck
  $parsed = $null
  if ($resp.Content) { try { $parsed = $resp.Content | ConvertFrom-Json } catch { $parsed = $resp.Content } }
  [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

$pass = 0; $fail = 0
function Check($label, $condition, $detail = '') {
  if ($condition) { $script:pass++; Write-Host "  OK   $label" }
  else { $script:fail++; Write-Host "  GAGAL $label $detail" -ForegroundColor Red }
}

$nik = '32' + (Get-Date -Format 'yyyyMMddHHmmss')
$nip = "UJI$stamp"
$code = "UJI$stamp"

Write-Host "`n== Daftar & filter =="
$r = Api GET '/api/v1/core/employees?work_base_id=1&per_page=5'
Check 'daftar karyawan 200' ($r.Status -eq 200) "status=$($r.Status)"
Check 'total 241' ($r.Body.meta.total -eq 241) "total=$($r.Body.meta.total)"
Check 'meta paginasi lengkap' ($null -ne $r.Body.meta.last_page -and $null -ne $r.Body.meta.per_page)
$r = Api GET '/api/v1/core/employees?work_base_id=1&search=AAH&per_page=100'
Check 'pencarian nama bekerja' ($r.Body.data.Count -ge 1) "dapat $($r.Body.data.Count)"
$r = Api GET '/api/v1/core/employees?work_base_id=1&department_id=6&per_page=100'
Check 'filter bagian bekerja' ($r.Body.data.Count -ge 1 -and ($r.Body.data | Where-Object { $_.department_id -ne 6 }).Count -eq 0)
$r = Api GET '/api/v1/core/employees?work_base_id=1&sort=name&direction=desc&per_page=1'
Check 'urut server bekerja' ($r.Status -eq 200 -and $r.Body.data.Count -eq 1)
$r = Api GET '/api/v1/core/employees/stats?work_base_id=1'
Check 'statistik 200 dan total 241' ($r.Status -eq 200 -and $r.Body.data.total -eq 241) "status=$($r.Status)"
$r = Api GET '/api/v1/core/dashboard'
Check 'dashboard tetap 200' ($r.Status -eq 200) "status=$($r.Status)"
Check 'KPI karyawan dashboard 225' ($r.Body.data.stats.total_karyawan -eq 225) "total=$($r.Body.data.stats.total_karyawan)"

Write-Host "`n== Izin =="
$r = Api GET '/api/v1/core/employees' $null 2
Check 'akun monitoring ditolak 403' ($r.Status -eq 403) "status=$($r.Status)"

Write-Host "`n== Buat karyawan =="
$payload = @{
  employee = @{ employee_code = $code; nip = $nip; nik = $nik; name = "UJI KARYAWAN $stamp" }
  profile = @{
    gender = 'L'; place_of_birth = 'Majalengka'; date_of_birth = '1990-01-02'
    religion = 'islam'; marital_status = 'single'; ptkp = 'K0'; bank_name = 'BCA'
    phone = '081200000000'; email = "uji$stamp@example.com"
  }
  placement = @{
    work_base_id = 1; department_id = 1; position_id = 32
    employment_status = 'contract'; contract_type = 'pkwt'; payroll_cycle = 'monthly'
    start_date = '2026-12-01'
  }
  families = @(@{ relation = 'spouse'; name = 'PASANGAN UJI'; gender = 'P'; is_dependent = $true })
}
$r = Api POST '/api/v1/core/employees' $payload
Check 'buat karyawan 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
if ($r.Status -ne 201) { exit 1 }
$empID = $r.Body.data.id
Check 'kode tersimpan' ($r.Body.data.employee_code -eq $code)

$duplicate = $payload.Clone()
$duplicate.employee = @{ name = 'DUPLIKAT UJI'; nik = $nik }
$r = Api POST '/api/v1/core/employees' $duplicate
Check 'NIK ganda ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"

$r = Api GET "/api/v1/core/employees/$empID"
Check 'detail 200' ($r.Status -eq 200)
Check 'profil tersimpan' ($r.Body.data.profile.gender -eq 'L' -and $r.Body.data.profile.ptkp -eq 'K0')
Check 'penempatan tersimpan' ($r.Body.data.placement.department_id -eq 1 -and $r.Body.data.placement.position_id -eq 32)
Check 'keluarga ikut tersimpan' ($r.Body.data.stats.families -eq 1)

Write-Host "`n== Ubah karyawan =="
$r = Api PUT "/api/v1/core/employees/$empID" @{
  employee = @{ name = "UJI KARYAWAN $stamp BARU" }
  profile = @{ phone = '081299999999' }
}
Check 'ubah 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
Check 'nama berubah' ($r.Body.data.name -like '*BARU')
Check 'telepon berubah' ($r.Body.data.profile.phone -eq '081299999999')
Check 'email lama tetap' ($r.Body.data.profile.email -eq "uji$stamp@example.com")

Write-Host "`n== Keluarga =="
$r = Api POST "/api/v1/core/employees/$empID/families" @{ relation = 'child'; name = 'ANAK UJI'; gender = 'L'; is_dependent = $true }
Check 'tambah keluarga 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$famID = $r.Body.data.id
$r = Api PUT "/api/v1/core/employees/$empID/families/$famID" @{ name = 'ANAK UJI BARU' }
Check 'ubah keluarga 200' ($r.Status -eq 200 -and $r.Body.data.name -eq 'ANAK UJI BARU')
$r = Api DELETE "/api/v1/core/employees/$empID/families/$famID"
Check 'hapus keluarga 200' ($r.Status -eq 200)

Write-Host "`n== Dokumen & berkas privat =="
$pdf = Join-Path $env:TEMP "uji-$stamp.pdf"
[IO.File]::WriteAllBytes($pdf, [Text.Encoding]::ASCII.GetBytes("%PDF-1.4`n1 0 obj<</Type/Catalog>>endobj`ntrailer<</Root 1 0 R>>`n%%EOF"))
$r = Upload "/api/v1/core/employees/$empID/documents" $pdf @{ document_type = 'ktp'; title = 'KTP Uji'; document_number = '3201000000000001' }
Check 'unggah dokumen 201' ($r.Status -eq 201) "status=$($r.Status) $($r.Body.error.message)"
$docID = $r.Body.data.id
$resp = Invoke-WebRequest -Uri "$base$($r.Body.data.download_url)" -Headers @{ Cookie = "hris_session=$(New-Session 1)" } -SkipHttpErrorCheck
Check 'unduh dokumen 200' ($resp.StatusCode -eq 200)
Check 'dokumen bertipe pdf' ($resp.Headers.'Content-Type' -like 'application/pdf*')
$resp = Invoke-WebRequest -Uri "$base$($r.Body.data.download_url)" -SkipHttpErrorCheck
Check 'unduh tanpa sesi ditolak 401' ($resp.StatusCode -eq 401) "status=$($resp.StatusCode)"
$resp = Invoke-WebRequest -Uri "$base/storage/private/" -SkipHttpErrorCheck
Check 'folder privat tidak disajikan publik' ($resp.StatusCode -eq 404) "status=$($resp.StatusCode)"
$r = Api DELETE "/api/v1/core/employees/$empID/documents/$docID"
Check 'hapus dokumen 200' ($r.Status -eq 200)

Write-Host "`n== Foto =="
$png = Join-Path $env:TEMP "uji-$stamp.png"
[IO.File]::WriteAllBytes($png, [Convert]::FromBase64String('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Z0p8AAAAASUVORK5CYII='))
$r = Upload "/api/v1/core/employees/$empID/photo" $png @{}
Check 'unggah foto 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
$resp = Invoke-WebRequest -Uri "$base/api/v1/core/employees/$empID/photo" -Headers @{ Cookie = "hris_session=$(New-Session 1)" } -SkipHttpErrorCheck
Check 'foto dapat diunduh' ($resp.StatusCode -eq 200 -and $resp.Headers.'Content-Type' -like 'image/png*')
$r = Api DELETE "/api/v1/core/employees/$empID/photo"
Check 'hapus foto 200' ($r.Status -eq 200)

Write-Host "`n== Papan penempatan =="
$r = Api GET '/api/v1/core/employees/placement'
Check 'papan 200' ($r.Status -eq 200 -and $r.Body.data.employees.Count -ge 241 -and $r.Body.data.columns.Count -ge 2) "employees=$($r.Body.data.employees.Count)"
$r = Api POST '/api/v1/core/employees/placement' @{ changes = @(@{ employee_id = 1; work_base_id = 1 }) }
Check 'tolak karyawan yang sudah ditempatkan' ($r.Status -eq 422) "status=$($r.Status)"

Write-Host "`n== Impor CSV =="
$options = (Api GET '/api/v1/core/employees/form-options').Body.data
$dept = $options.departments[0]
$pos = $options.positions | Where-Object { $_.department_id -eq $dept.id } | Select-Object -First 1
$importNIK = '39' + (Get-Date -Format 'yyyyMMddHHmmss')
$csvPath = Join-Path $env:TEMP "uji-$stamp.csv"
$csvText = "employee_code,nip,nik,name,gender,date_of_birth,work_base_code,department_code,position_code,employment_status,contract_type,payroll_cycle,start_date`n"
$csvText += "IMPOR$stamp,IMP$stamp,$importNIK,IMPOR UJI,L,1991-02-03,BASE-01,$($dept.code),$($pos.code),contract,pkwt,monthly,2026-12-01`n"
[IO.File]::WriteAllText($csvPath, $csvText, (New-Object Text.UTF8Encoding($true)))
$r = Upload '/api/v1/core/employees/import/preview' $csvPath @{}
Check 'pratinjau impor 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
Check 'satu baris sah' ($r.Body.data.summary.valid -eq 1) "summary=$($r.Body.data.summary | ConvertTo-Json -Compress)"

$r = Upload '/api/v1/core/employees/import' $csvPath @{}
Check 'impor 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
Check 'satu karyawan dibuat' ($r.Body.data.summary.created -eq 1)
$r = Api GET "/api/v1/core/employees?work_base_id=1&search=IMPOR%20UJI&per_page=10"
$importID = ($r.Body.data | Select-Object -First 1).id

Write-Host "`n== Impor ditolak utuh bila ada baris salah =="
$badCsv = Join-Path $env:TEMP "uji-bad-$stamp.csv"
$badText = "employee_code,nip,nik,name,gender,date_of_birth,work_base_code,department_code,position_code,employment_status,contract_type,payroll_cycle,start_date`n"
$badText += "IMPBAD$stamp,IMPB$stamp,$('38' + (Get-Date -Format 'yyyyMMddHHmmss')),GAGAL SATU,L,1991-02-03,BASE-01,$($dept.code),$($pos.code),contract,pkwt,monthly,2026-12-01`n"
$badText += "IMPBAD2$stamp,IMPB2$stamp,123,GAGAL DUA,L,1991-02-03,BASE-01,$($dept.code),$($pos.code),contract,pkwt,monthly,2026-12-01`n"
[IO.File]::WriteAllText($badCsv, $badText, (New-Object Text.UTF8Encoding($true)))
$r = Upload '/api/v1/core/employees/import/preview' $badCsv @{}
Check 'pratinjau menandai satu baris salah' ($r.Body.data.summary.invalid -eq 1) "summary=$($r.Body.data.summary | ConvertTo-Json -Compress)"
$r = Upload '/api/v1/core/employees/import' $badCsv @{}
Check 'impor campuran ditolak 422' ($r.Status -eq 422) "status=$($r.Status)"
$r = Api GET '/api/v1/core/employees?work_base_id=1&search=GAGAL%20SATU&per_page=10'
Check 'tidak ada baris yang tersimpan' ($r.Body.data.Count -eq 0) "dapat $($r.Body.data.Count)"

Write-Host "`n== Ekspor =="
$resp = Invoke-WebRequest -Uri "$base/api/v1/core/employees/export?work_base_id=1" -Headers @{ Cookie = "hris_session=$(New-Session 1)" } -SkipHttpErrorCheck
Check 'ekspor 200' ($resp.StatusCode -eq 200)
Check 'ekspor berisi header' ($resp.Content -like '*employee_code*name*')

Write-Host "`n== Arsip =="
$r = Api DELETE "/api/v1/core/employees/$empID"
Check 'arsip karyawan uji 200' ($r.Status -eq 200) "status=$($r.Status) $($r.Body.error.message)"
$r = Api GET "/api/v1/core/employees/$empID"
Check 'karyawan terarsip 404' ($r.Status -eq 404) "status=$($r.Status)"
if ($importID) {
  $r = Api DELETE "/api/v1/core/employees/$importID"
  Check 'arsip karyawan impor 200' ($r.Status -eq 200) "status=$($r.Status)"
}
$r = Api DELETE '/api/v1/core/employees/1'
Check 'tolak arsip karyawan berkontrak' ($r.Status -eq 409) "status=$($r.Status)"

Write-Host "`nHasil: $pass OK, $fail GAGAL"
if ($fail -gt 0) { exit 1 }
