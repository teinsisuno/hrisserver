# Verifikasi endpoint pengaturan halaman (page settings).
#
# Memakai cookie sesi bertanda tangan, jadi tidak perlu kata sandi akun.
# Skrip membuat satu baris uji, memeriksa validasi & izin, lalu menghapusnya
# sehingga tabel `page_settings` kembali ke keadaan semula.
#
# Prasyarat: API berjalan (APP_PORT di api/.env; default 8070).
$ErrorActionPreference = 'Stop'

$root = Join-Path $PSScriptRoot '..\..'
$envFile = Get-Content (Join-Path $root 'api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
$port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
if (-not $port) { $port = '8070' }
$base = "http://127.0.0.1:$port"

$superadmin = 1
$management = 7
$monitoring = 2

# Kunci uji yang sengaja memakai bentuk nama route.
$key = 'smoke.pagesetting'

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
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 12 -Compress) }
  $resp = Invoke-WebRequest @params
  $parsed = $null
  if ($resp.Content) { $parsed = $resp.Content | ConvertFrom-Json }
  return [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

$pass = 0
$fail = 0
function Check($label, $condition, $detail = '') {
  if ($condition) { $script:pass++; Write-Host ("  OK    {0}" -f $label) }
  else { $script:fail++; Write-Host ("  GAGAL {0} {1}" -f $label, $detail) -ForegroundColor Red }
}

Write-Host "`n== Daftar & keadaan awal =="
$list = Api $superadmin GET '/api/v1/core/page-settings'
Check 'GET daftar 200' ($list.Status -eq 200) "status $($list.Status)"
Check 'daftar berupa array' ($null -ne $list.Body.data -and $list.Body.data -isnot [pscustomobject]) "dapat $($list.Body.data)"

$awal = Api $superadmin GET "/api/v1/core/page-settings/$key"
Check 'GET halaman baru 200' ($awal.Status -eq 200) "status $($awal.Status)"
Check 'halaman baru is_default' ($awal.Body.data.is_default -eq $true)
Check 'settings awal objek kosong' (
  $awal.Body.data.settings -is [pscustomobject] -and
  @($awal.Body.data.settings.PSObject.Properties).Count -eq 0
)

Write-Host "`n== Simpan =="
$simpan = Api $superadmin PUT "/api/v1/core/page-settings/$key" @{
  settings = @{ columns = @('nama', 'email'); per_page = 25; urut = 'nama' }
}
Check 'PUT 200' ($simpan.Status -eq 200) "status $($simpan.Status) $($simpan.Body.error.message)"
Check 'is_default menjadi false' ($simpan.Body.data.is_default -eq $false)
Check 'kolom tersimpan' (($simpan.Body.data.settings.columns -join ',') -eq 'nama,email')
Check 'angka tersimpan sebagai angka' ($simpan.Body.data.settings.per_page -eq 25)
Check 'jejak updated_by terisi' ($simpan.Body.data.updated_by.id -eq $superadmin)
Check 'updated_at terisi' ([bool]$simpan.Body.data.updated_at)

$baca = Api $superadmin GET "/api/v1/core/page-settings/$key"
Check 'GET mengembalikan nilai tersimpan' (
  ($baca.Body.data.settings.columns -join ',') -eq 'nama,email' -and
  $baca.Body.data.settings.urut -eq 'nama'
)

$list2 = Api $superadmin GET '/api/v1/core/page-settings'
Check 'halaman uji muncul di daftar' (
  @($list2.Body.data | Where-Object page_key -eq $key).Count -eq 1
)

Write-Host "`n== Validasi =="
$array = Api $superadmin PUT "/api/v1/core/page-settings/$key" @{ settings = @(1, 2) }
Check 'settings array 422' (
  $array.Status -eq 422 -and [bool]$array.Body.error.fields.settings
) "status $($array.Status)"

$scalar = Api $superadmin PUT "/api/v1/core/page-settings/$key" @{ settings = 'bukan objek' }
Check 'settings string 422' (
  $scalar.Status -eq 422 -and [bool]$scalar.Body.error.fields.settings
) "status $($scalar.Status)"

$besar = Api $superadmin PUT "/api/v1/core/page-settings/$key" @{
  settings = @{ catatan = ('a' * 20000) }
}
Check 'settings lebih dari 16 KB 422' (
  $besar.Status -eq 422 -and $besar.Body.error.fields.settings -match '16 KB'
) "status $($besar.Status) $($besar.Body.error.fields.settings)"

$kunci = Api $superadmin PUT '/api/v1/core/page-settings/Bad_Key' @{ settings = @{} }
Check 'kunci halaman tidak sah 422' (
  $kunci.Status -eq 422 -and [bool]$kunci.Body.error.fields.page_key
) "status $($kunci.Status)"

$asing = Api $superadmin PUT "/api/v1/core/page-settings/$key" @{ settings = @{}; page_key = 'lain' }
Check 'field asing 422' ($asing.Status -eq 422 -and [bool]$asing.Body.error.fields.body) "status $($asing.Status)"

Write-Host "`n== Izin =="
$mgGet = Api $management GET "/api/v1/core/page-settings/$key"
Check 'management tanpa izin page.setting 403' ($mgGet.Status -eq 403) "status $($mgGet.Status)"
$mgPut = Api $management PUT "/api/v1/core/page-settings/$key" @{ settings = @{} }
Check 'management tidak bisa mengubah 403' (
  $mgPut.Status -eq 403 -and $mgPut.Body.error.resource -eq 'page.setting'
) "status $($mgPut.Status)"
$mon = Api $monitoring GET '/api/v1/core/page-settings'
Check 'monitoring 403' ($mon.Status -eq 403) "status $($mon.Status)"

Write-Host "`n== Hapus (kembali ke default) =="
$hapus = Api $superadmin DELETE "/api/v1/core/page-settings/$key"
Check 'DELETE 200' ($hapus.Status -eq 200) "status $($hapus.Status)"
Check 'is_default kembali true' ($hapus.Body.data.is_default -eq $true)
Check 'settings kosong lagi' (
  @($hapus.Body.data.settings.PSObject.Properties).Count -eq 0
)

$baca2 = Api $superadmin GET "/api/v1/core/page-settings/$key"
Check 'GET setelah hapus is_default' ($baca2.Body.data.is_default -eq $true)

$list3 = Api $superadmin GET '/api/v1/core/page-settings'
Check 'halaman uji tidak ada lagi di daftar' (
  @($list3.Body.data | Where-Object page_key -eq $key).Count -eq 0
)

Write-Host ("`nhasil: {0} lulus, {1} gagal" -f $pass, $fail)
if ($fail -gt 0) { exit 1 }
