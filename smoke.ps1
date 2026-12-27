# Smoke do Orbe no Windows (docs/SMOKE_WINDOWS.md).
# Uso:  .\smoke.ps1 [-Orbe .\dist\orbe.exe] [-Admin .\dist\orbe-admin.exe]
#       .\smoke.ps1 -Interactive   # abre cada fixture com --wait (Ctrl+Q fecha)
# Cria fixtures descartaveis (encodings, espacos e acentos no caminho),
# roda --version/--help/doctor/admin e confere que nenhum byte muda.
# Compativel com PowerShell 5.1 e 7. Nao pede administrador.
param(
    [string]$Orbe = ".\dist\orbe.exe",
    [string]$Admin = ".\dist\orbe-admin.exe",
    [string]$WorkDir = "",
    [switch]$Interactive,
    [switch]$Keep
)
$ErrorActionPreference = "Stop"

function Assert-ExitOk([string]$What) {
    if ($LASTEXITCODE -ne 0) { throw "$What saiu com codigo $LASTEXITCODE" }
}

if (-not (Test-Path -LiteralPath $Orbe)) { throw "orbe nao encontrado: $Orbe (compile ou passe -Orbe)" }
$Orbe = (Resolve-Path -LiteralPath $Orbe).Path
$hasAdmin = Test-Path -LiteralPath $Admin
if ($hasAdmin) { $Admin = (Resolve-Path -LiteralPath $Admin).Path }

if ($WorkDir -eq "") {
    $WorkDir = Join-Path ([IO.Path]::GetTempPath()) ("orbe-smoke-" + [Guid]::NewGuid().ToString("N").Substring(0, 8))
}
# Pasta e arquivos com espacos e acentos de proposito.
$dir = Join-Path $WorkDir "pasta com espacos e acentos ção"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
Write-Host "fixtures em: $dir"

$text = "ação coração`r`nsegunda linha`r`n"
$fixtures = @()
function Add-Fixture([string]$Name, [byte[]]$Bytes) {
    $path = Join-Path $dir $Name
    [IO.File]::WriteAllBytes($path, $Bytes)
    $script:fixtures += $path
}
$utf8 = New-Object Text.UTF8Encoding($false)
$utf8Bom = New-Object Text.UTF8Encoding($true)
function Join-Bytes([byte[]]$A, [byte[]]$B) {
    $out = New-Object byte[] ($A.Length + $B.Length)
    [Array]::Copy($A, 0, $out, 0, $A.Length)
    [Array]::Copy($B, 0, $out, $A.Length, $B.Length)
    return $out
}
Add-Fixture "utf8 ação.txt" $utf8.GetBytes($text)
Add-Fixture "utf8-bom.txt" (Join-Bytes $utf8Bom.GetPreamble() $utf8.GetBytes($text))
Add-Fixture "utf16le.txt" (Join-Bytes ([Text.Encoding]::Unicode.GetPreamble()) ([Text.Encoding]::Unicode.GetBytes($text)))
Add-Fixture "utf16be.txt" (Join-Bytes ([Text.Encoding]::BigEndianUnicode.GetPreamble()) ([Text.Encoding]::BigEndianUnicode.GetBytes($text)))
Add-Fixture "utf32le.txt" (Join-Bytes ([Text.Encoding]::UTF32.GetPreamble()) ([Text.Encoding]::UTF32.GetBytes($text)))
# Windows-1252: ç=0xE7 ã=0xE3, sem BOM (assumido, somente leitura ate confirmar).
Add-Fixture "windows1252.txt" ([byte[]](0x61, 0xE7, 0xE3, 0x6F, 0x0D, 0x0A))
Add-Fixture "COMMIT_EDITMSG" $utf8.GetBytes("mensagem de commit`n")
# Shift_JIS "konnichiwa" parcial (bytes validos, sem BOM).
Add-Fixture "shiftjis.txt" ([byte[]](0x82, 0xB1, 0x82, 0xF1, 0x0A))

$before = @{}
foreach ($f in $fixtures) { $before[$f] = (Get-FileHash -LiteralPath $f -Algorithm SHA256).Hash }

Write-Host "== --version / --help =="
& $Orbe --version; Assert-ExitOk "--version"
& $Orbe --help; Assert-ExitOk "--help"

Write-Host "== doctor (somente leitura) =="
& $Orbe doctor $dir; Assert-ExitOk "doctor"

if ($hasAdmin) {
    Write-Host "== orbe-admin status (somente leitura) =="
    & $Admin status; Assert-ExitOk "orbe-admin status"
} else {
    Write-Host "orbe-admin nao encontrado ($Admin): pulando"
}

if ($Interactive) {
    foreach ($f in $fixtures) {
        Write-Host "abrindo (edite e salve com Ctrl+S, ou so Ctrl+Q para sair sem mudar): $f"
        & $Orbe --wait $f
        Assert-ExitOk "--wait $f"
    }
    Write-Host "interactive: confira acima se cada encoding abriu legivel."
}

foreach ($f in $fixtures) {
    $after = (Get-FileHash -LiteralPath $f -Algorithm SHA256).Hash
    if (-not $Interactive -and $after -ne $before[$f]) {
        throw "fixture mudou sem edicao: $f"
    }
    Write-Host ("ok  {0}  sha256={1}" -f (Split-Path $f -Leaf), $after.Substring(0, 12))
}

if (-not $Keep -and -not $Interactive) {
    Remove-Item -LiteralPath $WorkDir -Recurse -Force
} else {
    Write-Host "fixtures mantidas em: $dir"
}
Write-Host "SMOKE OK"
