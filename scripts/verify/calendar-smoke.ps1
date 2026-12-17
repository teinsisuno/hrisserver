# Verifikasi Kalender Kerja & Hari Libur.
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
$year = 2098
$calendarID = $null

Write-Host "`n== Data kalender lama =="
$calendars = Api 1 GET '/api/v1/core/schedule/calendars?per_page=100'
Check 'daftar kalender 200' ($calendars.Status -eq 200) "status $($calendars.Status)"
Check 'minimal 2 kalender lama' ($calendars.Body.meta.total -ge 2) "total $($calendars.Body.meta.total)"
$cal2026 = $calendars.Body.data | Where-Object year -eq 2026
Check 'kalender 2026 ada' ($null -ne $cal2026)
Check 'kalender 2026 default' ($cal2026.is_default -eq $true)
Check 'akhir pekan 2026 Minggu saja' (($cal2026.weekend_days -join ',') -eq '7') "dapat $($cal2026.weekend_days -join ',')"
Check 'setengah hari 2026 kosong' (($cal2026.half_day_days -join ',') -eq '') "dapat $($cal2026.half_day_days -join ',')"

$holidays2026 = Api 1 GET "/api/v1/core/schedule/calendars/$($cal2026.id)/holidays"
Check 'hari libur 2026 200' ($holidays2026.Status -eq 200) "status $($holidays2026.Status)"
Check 'hari libur 2026 18 baris' ($holidays2026.Body.data.Count -eq 18) "dapat $($holidays2026.Body.data.Count)"
Check 'hari libur memuat tanggal' ($holidays2026.Body.data[0].date -match '^\d{4}-\d{2}-\d{2}$') "dapat $($holidays2026.Body.data[0].date)"

Write-Host "`n== Kalender baru =="
$created = Api 1 POST '/api/v1/core/schedule/calendars' @{
  code = "CAL-UJI-$stamp"; name = "Kalender Uji $stamp"; year = $year
  weekend_days = @(7); half_day_days = @(6); is_default = $true; is_active = $true
}
Check 'buat kalender 201' ($created.Status -eq 201) "status $($created.Status) $($created.Body.error.message)"
if ($created.Status -eq 201) { $calendarID = $created.Body.data.id }
Check 'kalender baru default' ($created.Body.data.is_default -eq $true)
Check 'hari libur mingguan tersimpan' (($created.Body.data.weekend_days -join ',') -eq '7') "dapat $($created.Body.data.weekend_days -join ',')"
Check 'setengah hari tersimpan' (($created.Body.data.half_day_days -join ',') -eq '6') "dapat $($created.Body.data.half_day_days -join ',')"

$badWeekend = Api 1 POST '/api/v1/core/schedule/calendars' @{
  code = "CAL-BAD-$stamp"; name = 'Kalender Salah'; year = $year; weekend_days = @(0, 8)
}
Check 'hari akhir pekan tidak sah 422' ($badWeekend.Status -eq 422) "status $($badWeekend.Status)"

$duplicateCode = Api 1 POST '/api/v1/core/schedule/calendars' @{
  code = "CAL-UJI-$stamp"; name = 'Duplikat'; year = 2099; weekend_days = @(6, 7)
}
Check 'kode kalender duplikat 422' ($duplicateCode.Status -eq 422) "status $($duplicateCode.Status)"

$overlap = Api 1 POST '/api/v1/core/schedule/calendars' @{
  code = "CAL-OVER-$stamp"; name = 'Hari Ganda'; year = 2097
  weekend_days = @(6); half_day_days = @(6)
}
Check 'hari libur dan setengah hari tidak boleh sama 422' ($overlap.Status -eq 422) "status $($overlap.Status)"

Write-Host "`n== Hari libur =="
$holiday = Api 1 POST "/api/v1/core/schedule/calendars/$calendarID/holidays" @{
  date = "$year-01-01"; name = "Tahun Baru $year"; type = 'nasional'
  is_national_holiday = $true; is_company_holiday = $false; is_active = $true
}
Check 'buat hari libur 201' ($holiday.Status -eq 201) "status $($holiday.Status) $($holiday.Body.error.message)"
$holidayID = $holiday.Body.data.id
Check 'jenis hari libur nasional' ($holiday.Body.data.type -eq 'nasional')

$duplicateHoliday = Api 1 POST "/api/v1/core/schedule/calendars/$calendarID/holidays" @{
  date = "$year-01-01"; name = "Tahun Baru $year"; type = 'nasional'
}
Check 'hari libur duplikat 409' ($duplicateHoliday.Status -eq 409) "status $($duplicateHoliday.Status)"
Check 'kode duplicate_holiday' ($duplicateHoliday.Body.error.code -eq 'duplicate_holiday') "code $($duplicateHoliday.Body.error.code)"

$badDate = Api 1 POST "/api/v1/core/schedule/calendars/$calendarID/holidays" @{
  date = '01-01-2098'; name = 'Tanggal Salah'; type = 'nasional'
}
Check 'tanggal tidak sah 422' ($badDate.Status -eq 422) "status $($badDate.Status)"

$holidayUpdate = Api 1 PUT "/api/v1/core/schedule/calendars/$calendarID/holidays/$holidayID" @{
  date = "$year-01-01"; name = "Tahun Baru $year (ubah)"; type = 'perusahaan'
  is_national_holiday = $false; is_company_holiday = $true; is_active = $true
}
Check 'ubah hari libur 200' ($holidayUpdate.Status -eq 200) "status $($holidayUpdate.Status)"
Check 'jenis berubah perusahaan' ($holidayUpdate.Body.data.type -eq 'perusahaan')

$deleteUsedCalendar = Api 1 DELETE "/api/v1/core/schedule/calendars/$calendarID"
Check 'hapus kalender berisi libur 409' ($deleteUsedCalendar.Status -eq 409) "status $($deleteUsedCalendar.Status)"
Check 'kode in_use' ($deleteUsedCalendar.Body.error.code -eq 'in_use') "code $($deleteUsedCalendar.Body.error.code)"

Write-Host "`n== Izin =="
$managementGet = Api 7 GET '/api/v1/core/schedule/calendars'
Check 'management boleh membaca 200' ($managementGet.Status -eq 200) "status $($managementGet.Status)"
$managementPost = Api 7 POST '/api/v1/core/schedule/calendars' @{
  code = "CAL-NO-$stamp"; name = 'Tidak Boleh'; year = $year; weekend_days = @(6, 7)
}
Check 'management tidak boleh membuat 403' ($managementPost.Status -eq 403) "status $($managementPost.Status)"
$auditorGet = Api 5 GET '/api/v1/core/schedule/calendars'
Check 'auditor ditolak di core 403' ($auditorGet.Status -eq 403) "status $($auditorGet.Status)"

Write-Host "`n== Bersih-bersih =="
if ($holidayID) {
  $deleteHoliday = Api 1 DELETE "/api/v1/core/schedule/calendars/$calendarID/holidays/$holidayID"
  Check 'hapus hari libur 200' ($deleteHoliday.Status -eq 200) "status $($deleteHoliday.Status)"
}
if ($calendarID) {
  $deleteCalendar = Api 1 DELETE "/api/v1/core/schedule/calendars/$calendarID"
  Check 'hapus kalender 200' ($deleteCalendar.Status -eq 200) "status $($deleteCalendar.Status)"
}

$after = Api 1 GET '/api/v1/core/schedule/calendars?per_page=100'
Check 'kalender lama tetap ada' ($after.Body.meta.total -ge 2) "total $($after.Body.meta.total)"

Write-Host "`n== Ringkasan =="
Write-Host ("  lulus: {0}  gagal: {1}" -f $pass, $fail)
if ($fail -gt 0) { exit 1 }
Write-Host "`nSMOKE KALENDER LOLOS"

