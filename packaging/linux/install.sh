#!/bin/sh
# Install the prebuilt Linux bundle for the current user.
set -eu
cd "$(dirname "$0")"
data=${XDG_DATA_HOME:-"$HOME/.local/share"}
bin="$HOME/.local/bin/f108-studio"
id=io.github.parsiya.f108-pro
entry="$data/applications/$id.desktop"
icon="$data/icons/hicolor/128x128/apps/$id.png"
case "${1:-}" in
    --uninstall)
        rm -f -- "$entry" "$icon" "$bin"
        exit 0 ;;
    '') ;;
    *) echo "Uso: ./install.sh [--uninstall]" >&2; exit 2 ;;
esac
test -x ./f108-studio || { echo "Ejecuta primero packaging/linux/build.sh desde el proyecto." >&2; exit 1; }
./check.sh --runtime
install -Dm644 "$id.png" "$icon"
install -d "$(dirname "$bin")" "$(dirname "$entry")"
tmp=$(mktemp -d "$(dirname "$bin")/.aula.XXXXXXXX")
trap 'rm -f -- "$tmp/f108-studio" "$tmp/app.desktop"; rmdir "$tmp"' EXIT
install -m755 ./f108-studio "$tmp/f108-studio"
# Use the full executable path even if the desktop session omits ~/.local/bin.
escaped=$(printf '%s' "$bin" | sed 's/[\\]/\\\\\\\\/g; s/["$`]/\\\\&/g; s/%/%%/g')
while IFS= read -r line; do
    case "$line" in
        Exec=*) printf 'Exec="%s"\n' "$escaped" ;;
        *) printf '%s\n' "$line" ;;
    esac
done < "$id.desktop" > "$tmp/app.desktop"
chmod 644 "$tmp/app.desktop"
mv -f -- "$tmp/f108-studio" "$bin"
mv -f -- "$tmp/app.desktop" "$entry"
printf 'AULA Studio instalado en %s\n' "$bin"
