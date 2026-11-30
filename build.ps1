# Builds both Windows architectures and a zip, the same way the release
# workflow does. Run from the repo root:  .\build.ps1
$ErrorActionPreference = "Stop"
$v = "0.2.0"
go test ./...
New-Item -ItemType Directory -Force dist | Out-Null
foreach ($arch in 'amd64','arm64') {
  $env:GOOS = 'windows'; $env:GOARCH = $arch
  go build -trimpath -ldflags "-s -w -X main.version=$v" -o "dist/lumio-startupwise.exe" ./cmd/lumio-startupwise
  $dir = "dist/lumio-startupwise-$v-windows-$arch"
  New-Item -ItemType Directory -Force $dir | Out-Null
  Move-Item -Force dist/lumio-startupwise.exe "$dir/lumio-startupwise.exe"
  Copy-Item README.md, LICENSE $dir
  Compress-Archive -Force -Path "$dir/*" -DestinationPath "dist/lumio-startupwise-$v-windows-$arch.zip"
}
Write-Host "Built dist/lumio-startupwise-$v-windows-amd64.zip and arm64.zip"
