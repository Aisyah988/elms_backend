param(
    [Parameter(Mandatory = $true)]
    [ValidateSet("local", "production")]
    [string]$Environment
)

$ProjectRoot = Split-Path -Parent $PSScriptRoot

$Source = Join-Path $ProjectRoot ".env.$Environment"
$Destination = Join-Path $ProjectRoot ".env"

if (-not (Test-Path $Source)) {
    Write-Host "ERROR: File $Source tidak ditemukan" -ForegroundColor Red
    exit 1
}

Copy-Item $Source $Destination -Force

Write-Host "Environment berhasil diubah ke: $Environment" -ForegroundColor Green