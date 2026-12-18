# Runs golang-migrate against the database in ../.env, so the connection
# string (and its password) never has to be typed or shown in the terminal.
#
#   .\scripts\migrate.ps1                 # migrate DATABASE_URL up
#   .\scripts\migrate.ps1 -Test           # migrate TEST_DATABASE_URL up
#   .\scripts\migrate.ps1 -Prod           # migrate PROD_DATABASE_URL (Neon) up
#   .\scripts\migrate.ps1 down 1          # roll back one step
#   .\scripts\migrate.ps1 version
param(
    [switch]$Test,
    [switch]$Prod,
    [Parameter(ValueFromRemainingArguments = $true)][string[]]$MigrateArgs = @('up')
)
$ErrorActionPreference = 'Stop'

$envFile = Join-Path $PSScriptRoot '..\..\.env'
if (-not (Test-Path $envFile)) { throw ".env not found at $envFile (copy .env.example)" }

# Read KEY=VALUE lines; real environment variables win over the file.
$vars = @{}
foreach ($line in Get-Content $envFile) {
    $t = $line.Trim()
    if ($t -eq '' -or $t.StartsWith('#') -or -not $t.Contains('=')) { continue }
    $k, $v = $t.Split('=', 2)
    $vars[$k.Trim()] = $v.Trim().Trim('"', "'")
}
if ($Test -and $Prod) { throw 'Use -Test or -Prod, not both' }
$key = if ($Test) { 'TEST_DATABASE_URL' } elseif ($Prod) { 'PROD_DATABASE_URL' } else { 'DATABASE_URL' }
$url = [Environment]::GetEnvironmentVariable($key)
if (-not $url) { $url = $vars[$key] }
if (-not $url) { throw "$key is not set in .env" }
if (-not $MigrateArgs -or $MigrateArgs.Count -eq 0) { $MigrateArgs = @('up') }

Write-Host "migrate $($MigrateArgs -join ' ') on $key"
# migrate can't parse Windows absolute paths (C:\...), so run from backend/
# and pass a relative path.
Push-Location (Join-Path $PSScriptRoot '..')
try {
    # migrate logs to stderr; don't let PowerShell treat that as a failure.
    $ErrorActionPreference = 'Continue'
    # Hide the password if migrate echoes the URL in an error message.
    & migrate -path migrations -database $url @MigrateArgs 2>&1 |
        ForEach-Object { "$_" -replace '://([^:/@]+):[^@]*@', '://$1:***@' }
    $code = $LASTEXITCODE
} finally {
    Pop-Location
}
exit $code
