#!/bin/sh
# Native CGO bundle. Source and binary artifacts intentionally have distinct names.
set -eu
cd "$(dirname "$0")/../.."
packaging/linux/check.sh --build
arch=$(go env GOARCH)
target="aula-studio-linux-$arch"
mkdir -p dist
stage=$(mktemp -d "$PWD/dist/.stage-XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
dest="$stage/$target"
mkdir -p "$dest"
modules=readonly
if [ -f vendor/modules.txt ]; then modules=vendor; fi
go build -mod="$modules" -buildvcs=false -trimpath -ldflags="-s -w" -o "$dest/f108-studio" ./cmd/f108-desktop
install -m755 packaging/linux/install.sh packaging/linux/check.sh "$dest/"
install -m644 packaging/linux/*.desktop packaging/linux/*.rules docs/guia-creador-efectos.md LICENSE LICENSE.aula-gui LICENSE.keylux THIRD_PARTY.md "$dest/"
sed 's|../../docs/guia-creador-efectos.md|guia-creador-efectos.md|g' packaging/linux/README.md > "$dest/README.md"
install -Dm644 examples/tft-gifs/README.md "$dest/examples/tft-gifs/README.md"
install -Dm644 internal/keylayout/key_coordinates.json "$dest/internal/keylayout/key_coordinates.json"
install -m644 cmd/f108-desktop/assets/aula-logo.png "$dest/io.github.parsiya.f108-pro.png"
{
    printf 'AULA Studio %s\n' "$(cat VERSION)"
    go version
    if test -r /etc/os-release; then sed -n 's/^PRETTY_NAME=//p' /etc/os-release; fi
    go version -m "$dest/f108-studio" | tail -n +2
} > "$dest/BUILDINFO"
# Include attribution for the modules actually linked into the desktop target.
if [ "$modules" = vendor ]; then
    # Some Go versions omit Module.Dir for vendored dependencies.
    awk '$1 == "dep" {print $2}' "$dest/BUILDINFO" | sort -u > "$stage/modules"
else
    go list -mod=readonly -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Dir}}{{end}}{{end}}' ./cmd/f108-desktop | sort -u > "$stage/modules"
fi
test -s "$stage/modules"
while read -r module root; do
    [ -n "$module" ] || continue
    if [ "$modules" = vendor ]; then root="$PWD/vendor/$module"; fi
    [ -d "$root" ] || { echo "No se halló la dependencia $module." >&2; exit 1; }
    for file in "$root"/LICENSE* "$root"/COPYING* "$root"/NOTICE*; do
        [ -f "$file" ] || continue
        install -Dm644 "$file" "$dest/licenses/$module/$(basename "$file")"
    done
done < "$stage/modules"
"$dest/check.sh" --runtime
if command -v desktop-file-validate >/dev/null; then
    desktop-file-validate "$dest/"*.desktop
fi
tar -czf "dist/$target.tar.gz" -C "$stage" "$target"
mkdir -p "dist/$target"
cp -a "$dest/." "dist/$target/"
(cd dist && sha256sum "$target.tar.gz" > "$target.tar.gz.sha256")
printf '%s\n' "$PWD/dist/$target.tar.gz"
