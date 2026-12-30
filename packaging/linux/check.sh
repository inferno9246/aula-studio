#!/bin/sh
# Inspect local requirements. This never installs packages or opens a HID device.
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
    --build)
        cd ../..
        for tool in go pkg-config cc c++ tar install sha256sum; do
            command -v "$tool" >/dev/null || { echo "Falta $tool. Consulta packaging/linux/README.md." >&2; exit 1; }
        done
        [ "$(go env GOOS)" = linux ] && [ "$(go env GOHOSTOS)" = linux ] &&
            [ "$(go env GOARCH)" = "$(go env GOHOSTARCH)" ] &&
            [ "$(go env CGO_ENABLED)" = 1 ] || {
                echo "Compila en Linux nativo para la arquitectura local con CGO_ENABLED=1." >&2
                exit 1
            }
        missing=''
        for dep in libusb-1.0 gl x11 xrandr xcursor xinerama xi xxf86vm wayland-client wayland-cursor wayland-egl xkbcommon; do
            pkg-config --exists "$dep" || missing="$missing $dep"
        done
        if [ -n "$missing" ]; then
            echo "Faltan bibliotecas de desarrollo en pkg-config:$missing" >&2
            echo "Consulta packaging/linux/README.md para tu distribución." >&2
            exit 1
        fi
        go version
        printf 'Compilación nativa · Linux %s · CGO y bibliotecas disponibles\n' "$(go env GOARCH)"
        ;;
    --runtime)
        test -x ./f108-studio || { echo "Falta el ejecutable en el paquete." >&2; exit 1; }
        results=$(LC_ALL=C ldd ./f108-studio 2>&1) || { echo "$results" >&2; exit 1; }
        if printf '%s\n' "$results" | grep -E 'not found|undefined symbol'; then
            echo "Faltan bibliotecas de ejecución o una versión compatible de glibc. Compila en la distribución de destino." >&2
            exit 1
        fi
        echo "Bibliotecas del ejecutable disponibles."
        if [ -z "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; then echo "Abre Studio desde una sesión gráfica."; fi
        command -v parec >/dev/null || echo "Música opcional: falta parec (PulseAudio o PipeWire con interfaz Pulse)."
        [ -n "${NIRI_SOCKET:-}" ] && command -v niri >/dev/null || echo "Detección automática de perfiles disponible en Niri."
        ;;
    *) echo "Uso: ./check.sh --build | --runtime" >&2; exit 2 ;;
esac
