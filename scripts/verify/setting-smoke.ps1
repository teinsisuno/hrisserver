# Verifikasi end-to-end modul Setting (profil cabang + identitas instalasi).
#
# Memakai cookie sesi bertanda tangan, jadi tidak perlu kata sandi akun.
# Data cabang diubah selama uji lalu dikembalikan ke keadaan semula; logo hanya
# diuji bila cabang belum punya logo, supaya aset pemilik aplikasi tidak hilang.
#
# Prasyarat: API berjalan (APP_PORT di api/.env; default 8091).
$ErrorActionPreference = 'Stop'

$root = Join-Path $PSScriptRoot '..\..'
$envFile = Get-Content (Join-Path $root 'api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
$port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
if (-not $port) { $port = '8091' }
$branchID = (($envFile | Where-Object { $_ -match '^BRANCH_ID=' }) -replace '^BRANCH_ID=', '')
$base = "http://127.0.0.1:$port"

# Akun uji: 1 superadmin, 7 management (lihat saja), 2 monitoring (tanpa akses).
$superadmin = 1
$management = 7
$monitoring = 2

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
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 8 -Compress) }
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

Write-Host "`n== Profil cabang =="
$profil = Api $superadmin GET '/api/v1/core/setting/branch'
Check 'GET profil 200' ($profil.Status -eq 200) "status $($profil.Status)"
Check 'kode cabang = BRANCH_ID' ($profil.Body.data.code -eq $branchID) "dapat $($profil.Body.data.code)"
Check 'env cocok' ($profil.Body.data.env.matches -eq $true)
Check 'zona waktu terisi' ([bool]$profil.Body.data.timezone)
Check 'nama perusahaan terisi' ([bool]$profil.Body.data.company_name)
Check 'nama cabang terisi' ([bool]$profil.Body.data.name)

$asli = $profil.Body.data

# Nilai null dikirim sebagai string kosong saat mengembalikan data, karena
# JSON null pada body PUT berarti "jangan diubah".
function As-Text($value) {
  if ($null -eq $value) { return '' }
  return [string]$value
}

Write-Host "`n== Validasi =="
$invalid = Api $superadmin PUT '/api/v1/core/setting/branch' @{
  company_name = ''; name = ''; timezone = 'Mars/Olympus'; email = 'salah'; npwp = '123'
}
$fields = $invalid.Body.error.fields
Check 'field tidak valid 422' ($invalid.Status -eq 422) "status $($invalid.Status)"
foreach ($field in 'company_name', 'name', 'timezone', 'email', 'npwp') {
  Check "error per field: $field" ([bool]$fields.$field)
}
$unknown = Api $superadmin PUT '/api/v1/core/setting/branch' @{ code = 'ZZZ' }
Check 'field asing 422' ($unknown.Status -eq 422 -and [bool]$unknown.Body.error.fields.body) "status $($unknown.Status)"

Write-Host "`n== Simpan sebagian =="
$namaUji = "$($asli.name) (api uji)"
$partial = Api $superadmin PUT '/api/v1/core/setting/branch' @{
  name = $namaUji; npwp = '01.234.567.8-901.000'
  pic_name = 'Budi Santoso'; hr_manager_name = 'Sari Dewi'
}
Check 'PUT sebagian 200' ($partial.Status -eq 200) "status $($partial.Status) $($partial.Body.error.message)"
Check 'nama cabang berubah' ($partial.Body.data.name -eq $namaUji)
Check 'nama perusahaan tidak ikut berubah' ($partial.Body.data.company_name -eq $asli.company_name)
Check 'email tidak ikut berubah' ($partial.Body.data.email -eq $asli.email)
Check 'NPWP dinormalkan jadi angka' ($partial.Body.data.npwp -eq '012345678901000') "dapat $($partial.Body.data.npwp)"
Check 'nama PIC tersimpan' ($partial.Body.data.pic_name -eq 'Budi Santoso')
Check 'nama HR Manager tersimpan' ($partial.Body.data.hr_manager_name -eq 'Sari Dewi')
Check 'jejak updated_by terisi' ($partial.Body.data.updated_by.id -eq $superadmin)

Write-Host "`n== Izin =="
$mgGet = Api $management GET '/api/v1/core/setting/branch'
Check 'management boleh melihat profil' ($mgGet.Status -eq 200) "status $($mgGet.Status)"
$mgPut = Api $management PUT '/api/v1/core/setting/branch' @{ name = 'Diubah management' }
Check 'management tanpa bit update 403' (
  $mgPut.Status -eq 403 -and $mgPut.Body.error.resource -eq 'branch.profile' -and $mgPut.Body.error.bit -eq 'update'
) "status $($mgPut.Status)"
$mgInst = Api $management GET '/api/v1/core/setting/instance'
Check 'management tanpa izin instance 403' ($mgInst.Status -eq 403) "status $($mgInst.Status)"
$monGet = Api $monitoring GET '/api/v1/core/setting/branch'
Check 'monitoring tanpa izin profil 403' ($monGet.Status -eq 403) "status $($monGet.Status)"

Write-Host "`n== Identitas instalasi =="
$inst = Api $superadmin GET '/api/v1/core/setting/instance'
Check 'GET instance 200' ($inst.Status -eq 200) "status $($inst.Status)"
Check 'kunci instalasi berbentuk kode@host/database' (
  $inst.Body.data.instance.key -match "^$([regex]::Escape($branchID))@.+/hris$"
) "dapat $($inst.Body.data.instance.key)"
Check 'branch_match benar' ($inst.Body.data.instance.branch_match -eq $true)
Check 'nama database hris' ($inst.Body.data.database.name -eq 'hris') "dapat $($inst.Body.data.database.name)"
Check 'migrasi terpasang >= 9' ($inst.Body.data.database.migrations -ge 9) "dapat $($inst.Body.data.database.migrations)"
Check 'migrasi 0090 tercatat' (
  @($inst.Body.data.database.recent_migrations | Where-Object version -eq '0090_branch_identity.sql').Count -eq 1
)
Check 'nama perusahaan ikut dikirim' ([bool]$inst.Body.data.instance.company_name)
Check 'storage dapat ditulis' ($inst.Body.data.storage.writable -eq $true) "path $($inst.Body.data.storage.path)"
Check 'versi aplikasi terisi' ([bool]$inst.Body.data.app.version)

Write-Host "`n== Storage publik =="
$daftar = Invoke-WebRequest -Uri "$base/storage/branch/" -SkipHttpErrorCheck
Check 'daftar folder storage 404' ([int]$daftar.StatusCode -eq 404) "status $($daftar.StatusCode)"

Write-Host "`n== Logo =="
$logoAwal = $asli.logo_url
if ($logoAwal) {
  Write-Host "  (dilewati) cabang sudah punya logo: $logoAwal"
} else {
  # PNG 1x1 transparan — cukup untuk menguji jalur unggah.
  $png = [Convert]::FromBase64String(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=='
  )
  $tmpPng = Join-Path $root 'tmp\logo-uji.png'
  [IO.File]::WriteAllBytes($tmpPng, $png)

  $upload = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/logo" -Method POST `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } `
    -Form @{ file = Get-Item $tmpPng } -SkipHttpErrorCheck
  $body = $upload.Content | ConvertFrom-Json
  Check 'unggah logo 200' ([int]$upload.StatusCode -eq 200) "status $($upload.StatusCode)"
  Check 'logo_url menunjuk /storage' ($body.data.logo_url -match '^/storage/branch/.+\.png$') "dapat $($body.data.logo_url)"

  $gambar = Invoke-WebRequest -Uri "$base$($body.data.logo_url)" -SkipHttpErrorCheck
  Check 'logo disajikan sebagai gambar' (
    [int]$gambar.StatusCode -eq 200 -and $gambar.Headers['Content-Type'] -contains 'image/png'
  ) "status $($gambar.StatusCode) tipe $($gambar.Headers['Content-Type'])"

  $bukanGambar = Join-Path $root 'tmp\bukan-gambar.txt'
  Set-Content -LiteralPath $bukanGambar -Value 'bukan gambar' -Encoding ascii
  $tolak = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/logo" -Method POST `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } `
    -Form @{ file = Get-Item $bukanGambar } -SkipHttpErrorCheck
  $tolakBody = $tolak.Content | ConvertFrom-Json
  Check 'berkas bukan gambar 422' (
    [int]$tolak.StatusCode -eq 422 -and [bool]$tolakBody.error.fields.file
  ) "status $($tolak.StatusCode)"

  $hapus = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/logo" -Method DELETE `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } -SkipHttpErrorCheck
  $hapusBody = $hapus.Content | ConvertFrom-Json
  Check 'hapus logo 200' ([int]$hapus.StatusCode -eq 200 -and -not $hapusBody.data.logo_url)
  Check 'berkas logo ikut terhapus' (@(Get-ChildItem (Join-Path $root 'storage\branch') -File -ErrorAction SilentlyContinue).Count -eq 0)

  Remove-Item -LiteralPath $tmpPng, $bukanGambar -ErrorAction SilentlyContinue
}

Write-Host "`n== Tanda tangan PIC =="
# PNG 1x1 transparan — cukup untuk menguji jalur unggah.
$png = [Convert]::FromBase64String(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=='
)
$tmpPng = Join-Path $root 'tmp\ttd-uji.png'
[IO.File]::WriteAllBytes($tmpPng, $png)

$sigAwal = $asli.pic_signature_url
if ($sigAwal) {
  Write-Host "  (dilewati) sudah ada tanda tangan: $sigAwal"
} else {
  $uploadSig = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/signature" -Method POST `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } `
    -Form @{ file = Get-Item $tmpPng } -SkipHttpErrorCheck
  $sigBody = $uploadSig.Content | ConvertFrom-Json
  Check 'unggah tanda tangan 200' ([int]$uploadSig.StatusCode -eq 200) "status $($uploadSig.StatusCode)"
  Check 'pic_signature_url menunjuk /storage' (
    $sigBody.data.pic_signature_url -match '^/storage/branch/signature-.+\.png$'
  ) "dapat $($sigBody.data.pic_signature_url)"

  $sigGambar = Invoke-WebRequest -Uri "$base$($sigBody.data.pic_signature_url)" -SkipHttpErrorCheck
  Check 'tanda tangan disajikan sebagai gambar' (
    [int]$sigGambar.StatusCode -eq 200 -and $sigGambar.Headers['Content-Type'] -contains 'image/png'
  ) "status $($sigGambar.StatusCode)"

  $bukanGambarSig = Join-Path $root 'tmp\bukan-ttd.txt'
  Set-Content -LiteralPath $bukanGambarSig -Value 'bukan tanda tangan' -Encoding ascii
  $tolakSig = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/signature" -Method POST `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } `
    -Form @{ file = Get-Item $bukanGambarSig } -SkipHttpErrorCheck
  $tolakSigBody = $tolakSig.Content | ConvertFrom-Json
  Check 'tanda tangan bukan gambar 422' (
    [int]$tolakSig.StatusCode -eq 422 -and [bool]$tolakSigBody.error.fields.file
  ) "status $($tolakSig.StatusCode)"

  $hapusSig = Invoke-WebRequest -Uri "$base/api/v1/core/setting/branch/signature" -Method DELETE `
    -Headers @{ Cookie = "hris_session=$(New-Session $superadmin)" } -SkipHttpErrorCheck
  $hapusSigBody = $hapusSig.Content | ConvertFrom-Json
  Check 'hapus tanda tangan 200' ([int]$hapusSig.StatusCode -eq 200 -and -not $hapusSigBody.data.pic_signature_url)
  Check 'berkas tanda tangan ikut terhapus' (
    @(Get-ChildItem (Join-Path $root 'storage\branch') -Filter 'signature-*' -File -ErrorAction SilentlyContinue).Count -eq 0
  )

  Remove-Item -LiteralPath $bukanGambarSig -ErrorAction SilentlyContinue
}
Remove-Item -LiteralPath $tmpPng -ErrorAction SilentlyContinue

Write-Host "`n== Kembalikan data asli =="
$restore = Api $superadmin PUT '/api/v1/core/setting/branch' @{
  company_name = As-Text $asli.company_name
  name         = As-Text $asli.name
  timezone     = As-Text $asli.timezone
  address      = As-Text $asli.address
  phone        = As-Text $asli.phone
  email        = As-Text $asli.email
  website      = As-Text $asli.website
  npwp         = As-Text $asli.npwp
  pic_name     = As-Text $asli.pic_name
  hr_manager_name = As-Text $asli.hr_manager_name
}
Check 'data asli kembali' (
  $restore.Status -eq 200 -and
  $restore.Body.data.name -eq $asli.name -and
  $restore.Body.data.company_name -eq $asli.company_name -and
  $restore.Body.data.email -eq $asli.email -and
  $restore.Body.data.npwp -eq $asli.npwp -and
  $restore.Body.data.pic_name -eq $asli.pic_name -and
  $restore.Body.data.hr_manager_name -eq $asli.hr_manager_name
) "status $($restore.Status)"

Write-Host ("`nhasil: {0} lulus, {1} gagal" -f $pass, $fail)
if ($fail -gt 0) { exit 1 }
