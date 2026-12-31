#!/bin/sh
# Curated source archive: no local profiles, hardware captures from user sessions,
# proprietary driver executables, firmware or unrelated legacy build outputs.
set -eu
cd "$(dirname "$0")/../.."
mkdir -p dist
name=aula-studio-source
tar -czf "dist/$name.tar.gz" --transform="s,^,$name/," --exclude='.git' \
    go.mod go.sum LICENSE LICENSE.aula-gui LICENSE.keylux THIRD_PARTY.md cmd/f108-desktop internal pkg/aula packaging/linux \
    README.md CONTRIBUTING.md VERSION docs examples/tft-gifs
(cd dist && sha256sum "$name.tar.gz" > "$name.tar.gz.sha256")
printf '%s\n' "$PWD/dist/$name.tar.gz"
