#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
for dir in installer patch; do
  mkdir -p "$dir/app"
  cp main.cjs preload.cjs backend.cjs renderer.js index.html package.json updater.cjs "$dir/app/"
done
mkdir -p dist
(cd installer && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o ../dist/VitalTournamentExplorer-Downloader.exe main.go)
(cd patch && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o ../dist/VitalTournamentExplorer-GitHub-Patch.exe main.go)
