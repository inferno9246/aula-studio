# AULA Studio para Linux

Configura tu **AULA F108 Pro** desde el escritorio de Linux. Studio detecta la conexión, muestra las funciones disponibles y permite probar la iluminación en un mapa del teclado antes de aplicarla.

[Instalación por distribución](packaging/linux/README.md) · [Guía de efectos](docs/guia-creador-efectos.md) · [Créditos y licencias](THIRD_PARTY.md)

![Onda central multicolor en la vista del teclado](docs/studio/lighting.png)

## Probar la primera beta

[**Descargar v0.1.0-beta.1 para Linux x86_64**](https://github.com/inferno9246/aula-studio/releases/tag/v0.1.0-beta.1) · [Reportar un fallo](https://github.com/inferno9246/aula-studio/issues/new?template=fallo.yml) · [Proponer una mejora](https://github.com/inferno9246/aula-studio/issues/new?template=mejora.yml)

Buscamos personas con un **AULA F108 Pro** para comprobar cómo se comporta en distintos escritorios de Linux. Si tienes cinco minutos, prueba por cable o con el receptor de 2.4 GHz.

1. Escribe en un editor de texto con Studio abierto y con la ventana en la bandeja.
2. En **Iluminación**, compara la vista previa de **Onda central** con el movimiento de las teclas. Pulsa **Aplicar al teclado** solo si quieres cambiar el efecto actual.
3. Sal de Studio desde la bandeja y observa si continúa la animación. Si pruebas con el receptor, comprueba también qué pasa al apagar y encender el teclado.

[**Compartir mi prueba de compatibilidad**](https://github.com/inferno9246/aula-studio/issues/new?template=compatibilidad.yml) · [Cómo contribuir con código o documentación](CONTRIBUTING.md)

### Antes de probar

Anota tu iluminación actual. La primera ronda se centra en escritura e iluminación. Evita sustituir macros o cargar un GIF si te falta el original. Por cable puedes respaldar las macros. La carga de pantalla reemplaza la animación anterior y la recuperación directa desde el teclado sigue pendiente.

Para los efectos reactivos puedes probar las pulsaciones en el mapa. La lectura del teclado en segundo plano es opcional. Los informes de GitHub son públicos. Omite el contenido de tus macros, las pulsaciones y los identificadores personales.

## Qué puedes hacer

- **Iluminación.** Elige un efecto del teclado, pinta teclas individuales o explora 34 plantillas. El modo Onda central se verificó en 2.4 GHz con Studio cerrado y tras apagar y encender el teclado.
- **Crear.** Combina capas, selecciona zonas, define fotogramas y crea efectos que reaccionan a las pulsaciones. Guarda el proyecto en JSON o intercambia fotogramas con Keylux para las teclas compatibles.
- **Perfiles.** Asocia la iluminación y las asignaciones a juegos y aplicaciones. Puedes activar perfiles manualmente en Linux o por ventana activa en Niri.
- **Teclas y macros.** Edita las capas normal y Fn, asigna secuencias y configura las repeticiones. Guarda una copia por cable antes de reemplazar la biblioteca de macros.
- **Pantalla.** Carga una imagen o un GIF por USB. Studio conserva una copia local de la última carga confirmada. Recuperar una animación directamente de la memoria del teclado sigue pendiente.

![Editor de capas, selección de teclas y línea de tiempo](docs/studio/creator.png)

## Qué conexión elegir

| Conexión | Funciones |
| --- | --- |
| Cable USB directo | Configuración, RGB en vivo, animación por tecla, copias de seguridad y carga de GIF. |
| Receptor USB-A de 2.4 GHz | Configuración, batería, efectos del teclado, colores fijos por tecla y reproducción opcional por bandas. |
| Bluetooth | Lectura de batería mediante BlueZ cuando está disponible y edición local de proyectos. |

En **Biblioteca de efectos**, activa **Usar animación del teclado** para elegir qué movimiento guardará el Aula. Varias plantillas comparten el mismo modo del teclado. Para reproducir el proyecto completo con sus capas y colores por tecla, conecta el cable y mantén Studio en ejecución. Puedes enviarlo a la bandeja del sistema.

## Compilar e instalar

Instala primero las [dependencias para tu distribución](packaging/linux/README.md#compilar-desde-el-código-fuente). Necesitas una sesión gráfica de Linux, Go, CGO, libusb y las bibliotecas gráficas de desarrollo.

```sh
git clone https://github.com/inferno9246/aula-studio.git
cd aula-studio
packaging/linux/check.sh --build
go mod download
packaging/linux/build.sh
dist/aula-studio-linux-$(go env GOARCH)/install.sh
```

Abre **AULA Studio** desde el menú de aplicaciones. Si Linux detecta el teclado y deniega el acceso, sigue la [guía de permisos USB](packaging/linux/README.md#acceso-al-teclado). Para probar la aplicación desde el código fuente, ejecuta `go run ./cmd/f108-desktop`.

## Pruebas

```sh
go test ./... -skip '^TestHW'
go vet ./...
packaging/linux/build.sh
packaging/linux/smoke.sh
```

Las pruebas automáticas usan dispositivos simulados. La última orden comprueba el instalador en un perfil temporal. Las pruebas físicas requieren activación explícita y pueden cambiar ajustes del teclado. Consulta la [guía para contribuir](CONTRIBUTING.md).

## Origen y créditos

AULA Studio es un proyecto comunitario mantenido por [@inferno9246](https://github.com/inferno9246). Parte de [f108-pro de Parsia Hakimian](https://github.com/parsiya/f108-pro), que documentó cómo se comunica el teclado y desarrolló la base en Go.

Esta edición incorpora la aplicación de escritorio en español con Fyne, amplía el soporte de USB y 2.4 GHz y añade el editor de efectos, los perfiles, la bandeja del sistema y el empaquetado para Linux. Agradecemos a AULA F108 Pro Linux Contributors las coordenadas de las teclas y a Keylux el mapa de LED del F75 que permite intercambiar animaciones.

[Licencia MIT](LICENSE) · [Fuentes, adaptaciones y avisos de terceros](THIRD_PARTY.md)
