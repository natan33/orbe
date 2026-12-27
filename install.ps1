# Orbe installer — sem administrador. Uso (release estavel mais recente):
#   irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 | iex
# Versao indicada (ex.: prerelease rc, que nao entra no "latest"):
#   irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 -OutFile install.ps1
#   .\install.ps1 -Version v0.1.0-rc.1
param([string]$Version = "latest", [string]$Repo = "natan33/orbe")
$ErrorActionPreference = "Stop"
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$asset = "orbe-windows-$arch.exe"
$url = if ($Version -eq "latest") { "https://github.com/$Repo/releases/latest/download/$asset" }
       else { "https://github.com/$Repo/releases/download/$Version/$asset" }
$dir = Join-Path $env:LOCALAPPDATA "Programs\Orbe"
New-Item -ItemType Directory -Force $dir | Out-Null
$tmp = Join-Path $env:TEMP ("orbe-" + [guid]::NewGuid() + ".exe")
curl.exe -fsSL $url -o $tmp
if ($LASTEXITCODE -ne 0) { throw "download falhou" }
# SHA-256 obrigatorio ao lado do asset
curl.exe -fsSL "$url.sha256" -o "$tmp.sha256"
if ($LASTEXITCODE -ne 0) { Remove-Item $tmp -Force; throw "checksum nao encontrado; abortando" }
$want = ((Get-Content "$tmp.sha256" -Raw) -split '\s+')[0].ToLower()
$got = (Get-FileHash $tmp -Algorithm SHA256).Hash.ToLower()
if ($want -ne $got) { Remove-Item $tmp,"$tmp.sha256" -Force; throw "SHA-256 nao confere" }
Move-Item $tmp (Join-Path $dir "orbe.exe") -Force
Remove-Item "$tmp.sha256" -Force
$path = [Environment]::GetEnvironmentVariable("Path", "User")
if (($path -split ';') -notcontains $dir) {
  [Environment]::SetEnvironmentVariable("Path", ($path.TrimEnd(';') + ';' + $dir), "User")
  $env:Path += ';' + $dir
}
Write-Host "Orbe instalado em $dir (sem admin). Abra um novo terminal: orbe arquivo.py"
