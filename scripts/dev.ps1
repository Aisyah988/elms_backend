# Pemakaian: .\scripts\dev.ps1 <task>   (jalankan dari root repo)
param([Parameter(Position = 0)][string]$Task = "help")

if (Test-Path .env) {
  Get-Content .env | ForEach-Object {
    if ($_ -match '^\s*([^#=\s]+)\s*=\s*(.*?)\s*$') {
      [Environment]::SetEnvironmentVariable($Matches[1], $Matches[2])
    }
  }
}
$db = $env:DATABASE_URL

function Run {
  & $args[0] $args[1..($args.Count - 1)]
  if ($LASTEXITCODE -ne 0) { throw "Perintah gagal (exit $LASTEXITCODE): $($args -join ' ')" }
}

switch ($Task) {
  "up"           { Run docker compose up -d db }
  "down"         { Run docker compose down }
  "migrate-up"   { Run migrate -path db/migrations -database $db up }
  "migrate-down" { Run migrate -path db/migrations -database $db down 1 }
  "seed"         { Run psql $db -v ON_ERROR_STOP=1 -f db/seeds/seed.sql }
  "demo"         { Run psql $db -v ON_ERROR_STOP=1 -f db/seeds/demo_data.sql }
  "db-test"      { Run psql $db -v ON_ERROR_STOP=1 -f db/tests/constraints_test.sql }
  "sqlc"         { Run sqlc generate }
  "fmt"          { Run gofmt -l -w . }
  "vet"          { Run go vet ./... }
  "test"         { Run go test ./... }
  "run"          { Run go run ./cmd/api }
  default        { Write-Host "Task: up down migrate-up migrate-down seed demo db-test sqlc fmt vet test run" }
}
