# Verifikasi end-to-end endpoint User Manager (IAM).
# Memakai cookie sesi bertanda tangan, jadi tidak perlu kata sandi akun.
$ErrorActionPreference = 'Stop'

$envFile = Get-Content (Join-Path $PSScriptRoot '..\..\api\.env')
$secret = (($envFile | Where-Object { $_ -match '^SESSION_SECRET=' }) -replace '^SESSION_SECRET=', '')
$port = (($envFile | Where-Object { $_ -match '^APP_PORT=' }) -replace '^APP_PORT=', '')
if (-not $port) { $port = '8070' }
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
  if ($null -ne $body) { $params.Body = ($body | ConvertTo-Json -Depth 8 -Compress) }
  $resp = Invoke-WebRequest @params
  $parsed = $null
  if ($resp.Content) { $parsed = $resp.Content | ConvertFrom-Json }
  return [pscustomobject]@{ Status = [int]$resp.StatusCode; Body = $parsed }
}

$pass = 0
$fail = 0
function Check($label, $condition, $detail = '') {
  if ($condition) { $script:pass++; Write-Host ("  OK   {0}" -f $label) }
  else { $script:fail++; Write-Host ("  GAGAL {0} {1}" -f $label, $detail) -ForegroundColor Red }
}

Write-Host "`n== Katalog & daftar =="
$catalog = Api 1 GET '/api/v1/core/permissions'
Check 'katalog 104 resource' ($catalog.Body.data.total -eq 104) "dapat $($catalog.Body.data.total)"
Check 'katalog berkelompok' ($catalog.Body.data.groups.Count -ge 10) "grup $($catalog.Body.data.groups.Count)"

$roles = Api 1 GET '/api/v1/core/roles'
Check 'daftar role 7' ($roles.Body.data.Count -eq 7) "dapat $($roles.Body.data.Count)"
Check 'superadmin all_permissions' ($roles.Body.data | Where-Object code -eq 'superadmin').all_permissions
$kasbonRole = $roles.Body.data | Where-Object code -eq 'kasbon'
$monitoringRole = $roles.Body.data | Where-Object code -eq 'monitoring'
$pengawasRole = $roles.Body.data | Where-Object code -eq 'pengawas'
Check 'role kasbon ada (1 izin)' ($kasbonRole.permission_count -eq 2) "izin $($kasbonRole.permission_count)"
Check 'role monitoring ada' ($null -ne $monitoringRole)
Check 'role pengawas ada' ($null -ne $pengawasRole)

Write-Host "`n== Akun lama sesuai permintaan =="
foreach ($case in @(
    @{ id = 2; email = 'hr@'; core = 'dashboard'; sup = 0 },
    @{ id = 3; email = 'hrast@'; core = 'dashboard'; sup = 0 },
    @{ id = 4; email = 'adm@'; core = 'dashboard,kasbon'; sup = 0 },
    @{ id = 5; email = 'hrbranch@'; core = ''; sup = 1 },
    @{ id = 6; email = 'hrbast@'; core = ''; sup = 1 }
  )) {
  $me = Api $case.id GET '/api/v1/auth/me'
  $coreKeys = @($me.Body.data.permissions.core.PSObject.Properties.Name | Sort-Object)
  $supKeys = @($me.Body.data.permissions.supervisor.PSObject.Properties.Name | Sort-Object)
  $coreOK = ($coreKeys -join ',') -eq $case.core
  $supOK = $supKeys.Count -eq $case.sup
  Check "$($case.email) core=[$($coreKeys -join ',')] sup=$($supKeys.Count)" ($coreOK -and $supOK)
}

$adm = Api 4 GET '/api/v1/auth/me'
Check 'adm memiliki C/U/D kasbon' (
  $adm.Body.data.permissions.core.kasbon.c -and
  $adm.Body.data.permissions.core.kasbon.u -and
  $adm.Body.data.permissions.core.kasbon.d)

Write-Host "`n== CRUD pengguna =="
$users = Api 1 GET '/api/v1/core/users?per_page=3'
Check 'daftar pengguna + meta' ($users.Body.meta.total -eq 7 -and $users.Body.data.Count -eq 3) "total $($users.Body.meta.total)"

$created = Api 1 POST '/api/v1/core/users' @{
  name = 'Uji Coba'; email = 'uji.coba@contoh.test'; password = 'rahasia123'
  role_ids = @($kasbonRole.id); work_base_scope_all = $true
}
Check 'buat pengguna 201' ($created.Status -eq 201) "status $($created.Status) $($created.Body.error.message)"
$tempUser = $created.Body.data.id
Check 'pengguna baru tanpa work base (scope_all)' ($created.Body.data.work_bases.Count -eq 0 -and $created.Body.data.work_base_scope_all)

$updated = Api 1 PUT "/api/v1/core/users/$tempUser" @{ name = 'Uji Coba Diubah'; is_active = $true }
Check 'ubah pengguna 200' ($updated.Status -eq 200 -and $updated.Body.data.name -eq 'Uji Coba Diubah')

$pwd = Api 1 POST "/api/v1/core/users/$tempUser/password" @{ password = 'rahasia456' }
Check 'reset kata sandi 200' ($pwd.Status -eq 200) "status $($pwd.Status)"

Write-Host "`n== Role & matriks izin =="
$newRole = Api 1 POST '/api/v1/core/roles' @{ code = 'uji_role'; name = 'Role Uji'; engine_access = @('core') }
Check 'buat role 201' ($newRole.Status -eq 201) "status $($newRole.Status) $($newRole.Body.error.message)"
$roleID = $newRole.Body.data.id

$matrix = Api 1 PUT "/api/v1/core/roles/$roleID/permissions" @{
  items = @(
    @{ resource = 'dashboard'; v = $true }
    @{ resource = 'employee.import'; v = $false; c = $true; u = $true }
    @{ resource = 'kasbon'; v = $true; c = $true }
  )
}
Check 'simpan matriks 200' ($matrix.Status -eq 200) "status $($matrix.Status) $($matrix.Body.error.message)"
$impor = $matrix.Body.data.items | Where-Object resource -eq 'employee.import'
Check 'aksi impor dipaksa V=1, hanya C' ($impor.v -and $impor.c -and -not $impor.u) "v=$($impor.v) c=$($impor.c) u=$($impor.u)"
$kasbon = $matrix.Body.data.items | Where-Object resource -eq 'kasbon'
Check 'kasbon disimpan apa adanya' ($kasbon.v -and $kasbon.c -and -not $kasbon.u)

$badMatrix = Api 1 PUT "/api/v1/core/roles/$roleID/permissions" @{ items = @(@{ resource = 'tidak.ada' }) }
Check 'resource tak dikenal 422' ($badMatrix.Status -eq 422) "status $($badMatrix.Status)"

$reloaded = Api 1 GET "/api/v1/core/roles/$roleID"
Check 'role memuat 3 izin' ($reloaded.Body.data.permission_count -eq 3) "dapat $($reloaded.Body.data.permission_count)"

$delRole = Api 1 DELETE "/api/v1/core/roles/$roleID"
Check 'hapus role 200' ($delRole.Status -eq 200) "status $($delRole.Status)"

Write-Host "`n== Pengaman =="
$self = Api 1 DELETE '/api/v1/core/users/1'
Check 'hapus akun sendiri 409' ($self.Status -eq 409 -and $self.Body.error.code -eq 'self_delete') "status $($self.Status)"
$selfRole = Api 1 PUT '/api/v1/core/users/1' @{ role_ids = @(1) }
Check 'ubah role sendiri 409' ($selfRole.Status -eq 409 -and $selfRole.Body.error.code -eq 'self_role_change') "status $($selfRole.Status)"
$dup = Api 1 POST '/api/v1/core/users' @{ name = 'Duplikat'; email = 'hr@uranop.com'; password = 'rahasia123'; work_base_scope_all = $true }
Check 'email duplikat 422' ($dup.Status -eq 422 -and $dup.Body.error.fields.email) "status $($dup.Status)"
$noBase = Api 1 POST '/api/v1/core/users' @{ name = 'Tanpa Work Base'; email = 'tanpa.base@contoh.test'; password = 'rahasia123'; work_base_scope_all = $false }
Check 'tanpa work base 422' ($noBase.Status -eq 422 -and $noBase.Body.error.fields.work_base_ids) "status $($noBase.Status)"
$sysRole = Api 1 DELETE '/api/v1/core/roles/1'
Check 'hapus role sistem 409' ($sysRole.Status -eq 409 -and $sysRole.Body.error.code -eq 'system_role') "status $($sysRole.Status)"
$forbidden = Api 2 GET '/api/v1/core/users'
Check 'hrmanager (monitoring) tanpa izin user 403' ($forbidden.Status -eq 403) "status $($forbidden.Status)"

Write-Host "`n== Bersih-bersih =="
$delUser = Api 1 DELETE "/api/v1/core/users/$tempUser"
Check 'hapus pengguna uji 200' ($delUser.Status -eq 200) "status $($delUser.Status)"

Write-Host ("`nhasil: {0} lulus, {1} gagal" -f $pass, $fail)
if ($fail -gt 0) { exit 1 }

