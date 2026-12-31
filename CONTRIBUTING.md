# Participar en AULA Studio para Linux

¿Tienes un AULA F108 Pro? Un resultado que funciona en tu distribución nos ayuda a decidir qué combinaciones podemos recomendar. También puedes revisar los textos, mejorar una plantilla o enviar una prueba con un dispositivo simulado.

## Probar el teclado

Descarga la [beta y su suma de verificación](https://github.com/inferno9246/aula-studio/releases/tag/v0.1.0-beta.1) y sigue los [pasos de instalación](packaging/linux/README.md). Cierra cualquier otra herramienta de configuración del teclado. Prueba una conexión por vez y anota el modo que detecta Studio.

1. **Escritura.** Abre un editor de texto vacío. Escribe antes de iniciar Studio, con la ventana abierta y tras enviarla a la bandeja. Anota si alguna tecla dejó de responder. Para el informe basta indicar si funcionó.
2. **Vista previa.** En Iluminación elige Onda central multicolor. Compara el centro y el sentido del barrido en pantalla y en las teclas. Aplicar sustituye la iluminación actual. Si quieres recuperarla, anota primero el modo, el brillo, la velocidad y el color.
3. **Persistencia.** Sal de Studio desde el menú de la bandeja. Comprueba si la onda continúa. En 2.4 GHz, si puedes, apaga y vuelve a encender el Aula y comprueba qué efecto aparece tras el arranque.

[Envía el resultado de tu prueba](https://github.com/inferno9246/aula-studio/issues/new?template=compatibilidad.yml) o [reporta un fallo reproducible](https://github.com/inferno9246/aula-studio/issues/new?template=fallo.yml). Si ya existe un informe para tu combinación de modelo y conexión, añade los datos nuevos allí.

## Qué incluir en un informe

Indica el modelo de la etiqueta, distribución y versión, escritorio, sesión gráfica, versión de Studio y conexión. Si compilaste desde el repositorio, puedes copiar el resultado de `git rev-parse --short HEAD`. En un paquete descargado, consulta `BUILDINFO`.

Los informes son públicos. Recorta las capturas y omite nombres de usuario, números de serie, direcciones Bluetooth, pulsaciones, perfiles y macros. Para reproducir un problema, basta un ejemplo inventado. Si la aplicación falla al arrancar, incluye solo las líneas relevantes del error.

La lectura de pulsaciones en segundo plano es opcional. Las pruebas iniciales pueden hacerse con esa opción desactivada. Si el Aula deja de escribir, cierra Studio desde la bandeja, reconecta el teclado y describe qué acción precedió al fallo.

## Proponer un cambio

1. Revisa los [issues abiertos](https://github.com/inferno9246/aula-studio/issues) o plantea una mejora con un ejemplo de uso.
2. Crea un fork y abre una rama desde `main`. Sigue la [guía de dependencias de Linux](packaging/linux/README.md#compilar-desde-el-código-fuente).
3. Para corregir un fallo, añade una prueba que lo reproduzca cuando sea posible. Los paquetes `pkg/aula` y `cmd/f108-desktop` incluyen ejemplos de dispositivos simulados.
4. Ejecuta las comprobaciones desde la raíz del proyecto.

```sh
packaging/linux/check.sh --build
go mod download
go mod verify
go test ./... -skip '^TestHW'
go vet ./...
packaging/linux/build.sh
packaging/linux/smoke.sh
```

El último paso prueba la instalación, actualización y desinstalación con un perfil temporal. Las pruebas `TestHW` usan hardware real y algunas escriben ajustes persistentes. Lee cada prueba antes de activarla. En un cambio de protocolo, documenta la conexión y el método usado para restaurar el estado anterior. Indica qué parte pudiste comprobar físicamente.

Abre un pull request hacia `main`. Explica cómo reproducir el cambio y añade una captura con datos ficticios si modifica la interfaz. Para cambios de iluminación, indica si el efecto se ejecuta en el firmware, por transmisión RGB o mediante bandas. Puedes contribuir en español o inglés.
