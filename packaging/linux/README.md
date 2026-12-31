# AULA Studio para Linux

Aplicación de escritorio comunitaria en español para el AULA F108 Pro. Funciona por cable USB y receptor de 2.4 GHz. Bluetooth permite consultar la batería y trabajar en proyectos locales. Para comprobar la iluminación de una tecla, abre **Iluminación → Por tecla**, elige un color y pulsa **Aplicar al teclado**.

## Instalar un paquete compilado

Elige el paquete **x86_64** de tu distribución en [la primera beta](https://github.com/inferno9246/aula-studio/releases/tag/v0.1.0-beta.1). Descarga también el archivo del mismo nombre que termina en `.sha256`. Guarda ambos en la misma carpeta. El paquete contiene un ejecutable y un instalador para tu usuario.

| Distribución | Archivo |
| --- | --- |
| Arch Linux | `aula-studio-linux-amd64-arch.tar.gz` |
| Debian 13 | `aula-studio-linux-amd64-debian13.tar.gz` |
| Fedora 45 | `aula-studio-linux-amd64-fedora45.tar.gz` |

Desde la carpeta de descarga, ejecuta este ejemplo para **Debian 13**. Ajusta `distro` a `arch` o `fedora45` según el paquete que elegiste. Si falla la comprobación SHA-256, descarga de nuevo el archivo y su suma antes de extraerlo.

```sh
distro=debian13
archivo="aula-studio-linux-amd64-$distro.tar.gz"
sha256sum -c "$archivo.sha256" &&
tar -xzf "$archivo" &&
cd aula-studio-linux-amd64 &&
./check.sh --runtime &&
./install.sh
```

Usa una carpeta de extracción nueva para cada versión. El archivo `BUILDINFO` identifica la versión, el entorno y las dependencias. Si tu distribución o arquitectura es distinta o la versión de glibc es anterior, sigue las instrucciones para compilar desde el código fuente.

Abre **AULA Studio** desde el menú de aplicaciones o ejecuta `~/.local/bin/f108-studio`. También puedes abrir el binario directamente con `./f108-studio`. Cierra Studio antes de actualizarlo. El instalador reemplaza el ejecutable, el icono y la entrada del menú del usuario. Para desinstalar, ejecuta `./install.sh --uninstall` desde el paquete. Los perfiles, efectos, copias y preferencias se conservan en `${XDG_CONFIG_HOME:-$HOME/.config}/f108-pro`.

Necesitas una sesión gráfica de Linux con OpenGL, X11 o Wayland, libusb 1.0, xkbcommon, las bibliotecas cliente Wayland y las extensiones Xcursor, Xrandr, Xinerama, Xi y Xxf86vm. El diagnóstico comprueba los enlaces dinámicos. En una sesión sin pantalla, esa comprobación cubre solo las bibliotecas. Si el cargador muestra `GLIBC_x.y not found`, usa la compilación local descrita abajo.

## Ventana y bandeja del sistema

Las secciones se ordenan a la izquierda y terminan en **Dispositivo**. Las opciones cambian según la conexión. **A la bandeja** oculta Studio y mantiene los perfiles y la reproducción activos. Pulsa el logotipo AULA o vuelve a abrir el lanzador para mostrar la misma ventana. Haz clic derecho en el icono para mostrar la ventana, ocultarla, detener el efecto o salir. La opción **Al cerrar** alterna entre enviar la ventana a la bandeja y salir al pulsar la X. **Salir de AULA Studio** termina la sesión, incluso cuando la ventana está oculta.

La bandeja utiliza el servicio StatusNotifier de la sesión D-Bus. En Niri con Waybar, habilita el módulo `tray`. En GNOME se necesita soporte de AppIndicator. Si el escritorio carece de un anfitrión de bandeja activo al iniciar Studio, se conserva el cierre normal. La reproducción de software dura mientras Studio está en ejecución.

## Compilar desde el código fuente

Usa Linux, Go **1.24.5 o posterior** según go.mod, un compilador C/C++, pkg-config, CGO y las cabeceras nativas. Comprueba la versión con `go version`. Si la distribución ofrece una versión de Go anterior, instala una versión compatible siguiendo [Go para Linux](https://go.dev/doc/install) o habilita la selección automática de toolchain mediante `GOTOOLCHAIN=auto`. Los siguientes comandos se ejecutan en el equipo de destino. Los nombres de paquete pueden variar con la versión de cada distribución.

**Arch / EndeavourOS / Manjaro**

```sh
sudo pacman -S --needed base-devel go pkgconf libusb libglvnd libx11 libxcursor libxrandr libxinerama libxi libxxf86vm wayland libxkbcommon
```

**Debian / Ubuntu / Linux Mint**

```sh
sudo apt update
sudo apt install golang-go build-essential pkg-config libusb-1.0-0-dev libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev ca-certificates
```

**Fedora**

```sh
sudo dnf install golang gcc gcc-c++ pkgconf-pkg-config libusb1-devel libglvnd-devel libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel wayland-devel libxkbcommon-devel
```

**openSUSE Tumbleweed**

```sh
sudo zypper install go gcc gcc-c++ pkg-config libusb-1_0-devel Mesa-libGL-devel libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel wayland-devel libxkbcommon-devel
```

Desde la raíz del proyecto, la primera compilación descarga los módulos de Go. El script usa la arquitectura local y comprueba las bibliotecas antes de compilar.

```sh
packaging/linux/check.sh --build
go mod download
go mod verify
go test ./cmd/f108-desktop ./internal/... ./pkg/aula -skip '^TestHW'
packaging/linux/build.sh
dist/aula-studio-linux-$(go env GOARCH)/install.sh
```

La carpeta dist contiene el paquete nativo y su suma SHA-256. Para generar un paquete de fuentes de Studio para otros usuarios, ejecuta `packaging/linux/source.sh` en el repositorio. Incluye la aplicación de escritorio, código común, pruebas y guía. Las pruebas físicas quedan desactivadas por omisión. Ejecuta `packaging/linux/smoke.sh` para comprobar el instalador en un directorio temporal sin modificar tu sesión de escritorio.

## Comprobación antes de compartir

Publica la suma SHA-256 junto a cada archivo e indica la distribución y arquitectura concretas. Conserva las licencias que incluye el paquete. Para probar el paquete sin escribir en el Aula, ejecuta `packaging/linux/smoke.sh` desde el repositorio. Usa un perfil temporal y comprueba la actualización, el lanzador, el icono, los permisos del ejecutable y la conservación de la configuración al desinstalar.

La aplicación se ha compilado en Arch Linux y en contenedores Debian 13 y Fedora 45 sobre x86_64. Las pruebas de contenedor verifican el enlazado y el instalador sin conectar un teclado. En Ubuntu, Mint, Manjaro y openSUSE se incluyen instrucciones de compilación para comprobar en la distribución de destino. En Wayland conviene probar la escala configurada por el compositor. Si usas una pantalla pequeña, las áreas de trabajo grandes permiten desplazamiento.

## Acceso al teclado

Si Studio detecta el Aula pero falla al abrir el dispositivo por permisos, instala la regla opcional desde la carpeta del paquete. Desde el repositorio, el archivo está en `packaging/linux/`. La regla usa uaccess para la sesión local activa y limita el receptor a su interfaz de configuración 03. Se requiere un sistema con udev y gestión de sesiones compatible con uaccess.

```sh
sudo install -m644 70-aula-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
```

Reconecta el cable o receptor y ejecuta Studio con tu usuario habitual. Para retirar la regla, elimina únicamente el archivo instalado, recarga las reglas y reconecta. Los efectos reactivos en segundo plano usan lectura opcional de eventos del propio Aula con los permisos de entrada de tu sesión.

## Funciones opcionales y límites

- **Música** requiere `parec` y una fuente PulseAudio o PipeWire con compatibilidad Pulse. En Debian y Ubuntu instala `pulseaudio-utils`; en Arch, `libpulse`.
- **Perfiles automáticos** utilizan Niri y su IPC de sesión. En otros escritorios puedes activar los perfiles manualmente.
- **Bluetooth** requiere BlueZ y el bus de sistema D-Bus para el porcentaje. El modo USB solo muestra una lectura directa cuando Linux expone una batería del propio teclado.
- **Crear** reproduce RGB por tecla con cable. En 2.4 GHz, la biblioteca permite elegir una animación del teclado, guardar un fotograma fijo o reproducir por bandas.
- **Pantalla** requiere USB y admite archivos GIF de 240 × 135 hasta 141 cuadros. Studio exporta el original local de la última carga confirmada. La extracción directa de la memoria TFT sigue pendiente.
- **Macros** permite leer la biblioteca física por cable. El envío de biblioteca mediante receptor sustituye el conjunto completo. Conserva una copia antes de modificarlo.

Consulta también la [guía de efectos](../../docs/guia-creador-efectos.md) incluida en el paquete y las [dependencias de Fyne](https://docs.fyne.io/started/quick/).

## Preparar compilaciones aisladas con Docker y BuildKit

Extrae el archivo de fuentes y entra en `aula-studio-source`. Ejecuta los siguientes comandos desde esa carpeta limpia. Docker descarga las imágenes oficiales y los paquetes de desarrollo. Cada etapa compila y prueba el instalador en un directorio temporal, sin acceso USB o a la sesión de escritorio. La primera compilación necesita espacio para las capas, dependencias y caché de Go.

```sh
docker build -f packaging/linux/Containerfile --build-arg DISTRO=debian --output type=local,dest=dist/debian13 .
docker build -f packaging/linux/Containerfile --build-arg DISTRO=fedora --output type=local,dest=dist/fedora45 .
```

Mantén los dos resultados en carpetas separadas. Cada una contiene el mismo nombre de archivo para la misma arquitectura, con bibliotecas de base específicas. El objetivo Linux usa CGO; compila cada arquitectura en un entorno nativo compatible. Para comprobar una copia aislada con módulos locales se puede ejecutar `go mod vendor` dentro de la carpeta de fuentes antes de compilar.
