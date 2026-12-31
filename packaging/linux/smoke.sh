#!/bin/sh
# Validate only the packaged files. Use disposable XDG paths with spaces.
set -eu
cd "$(dirname "$0")/../.."
version=$(cat VERSION)
target="aula-studio-linux-$(go env GOARCH)"
dir=$(mktemp -d)
trap 'rm -rf -- "$dir"' EXIT
(cd dist && sha256sum -c "$target.tar.gz.sha256")
tar -xzf "dist/$target.tar.gz" -C "$dir"
export HOME="$dir/Perfil de prueba" XDG_DATA_HOME="$dir/datos locales"
mkdir -p "$HOME/.config/f108-pro"
printf '%s\n' "perfil de prueba" > "$HOME/.config/f108-pro/keep"
cd "$dir/$target"
test -s licenses/fyne.io/fyne/v2/LICENSE
grep -Fqx "AULA Studio $version" BUILDINFO
./install.sh
./install.sh
entry="$XDG_DATA_HOME/applications/io.github.parsiya.f108-pro.desktop"
test -s "$XDG_DATA_HOME/icons/hicolor/128x128/apps/io.github.parsiya.f108-pro.png"
grep -Fqx "Exec=\"$HOME/.local/bin/f108-studio\"" "$entry"
test "$(sha256sum < f108-studio)" = "$(sha256sum < "$HOME/.local/bin/f108-studio")"
if command -v desktop-file-validate >/dev/null; then desktop-file-validate "$entry"; fi
./install.sh --uninstall
test ! -e "$entry"
test ! -e "$HOME/.local/bin/f108-studio"
test ! -e "$XDG_DATA_HOME/icons/hicolor/128x128/apps/io.github.parsiya.f108-pro.png"
grep -Fqx 'perfil de prueba' "$HOME/.config/f108-pro/keep"
echo "Instalación, actualización y desinstalación correctas."
