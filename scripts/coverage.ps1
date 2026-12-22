# Run from any directory. Include both cmd packages, exclude generated protobuf code.
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $packages = @(go list ./... | Where-Object { $_ -notmatch '/internal/pb(/|$)' })
    if ($LASTEXITCODE -ne 0 -or $packages.Count -eq 0) { throw 'go list failed' }

    $targets = $packages -join ','
    go test "-coverpkg=$targets" "-coverprofile=unit-coverage.out" -count=1 @packages
    if ($LASTEXITCODE -ne 0) { throw 'Unit tests failed' }

    $summary = go tool cover "-func=unit-coverage.out" | Select-Object -Last 1
    if ($LASTEXITCODE -ne 0 -or $summary -notmatch '([0-9.]+)%') { throw 'Invalid coverage report' }
    $coverage = [double]::Parse($Matches[1], [cultureinfo]::InvariantCulture)
    Write-Output "Unit coverage excluding generated internal/pb: $coverage%"
    if ($coverage -lt 85) { throw 'Coverage below 85%' }
}
finally {
    Pop-Location
}
