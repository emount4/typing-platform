$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $env:PORT = '8080'
    $env:SECRET = 'local-mock-only-secret'
    $env:USE_MOCK_API = 'true'
    go run ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'Go service failed' }
} finally {
    Pop-Location
}
