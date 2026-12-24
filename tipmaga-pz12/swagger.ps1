$env:Path += ";$env:USERPROFILE\go\bin"
swag init -g cmd/api/main.go -o docs --parseInternal --parseDependency
Copy-Item docs\swagger.yaml api\openapi.yaml -Force
Write-Host "Docs regenerated."