# Créditos de AULA Studio para Linux

- **Protocolo y comunicación con el teclado.** [f108-pro](https://github.com/parsiya/f108-pro) de Parsia Hakimian aportó la base en Go y la documentación del protocolo HID. Studio adapta esa base a la interfaz de escritorio, amplía las operaciones por cable y receptor e incluye pruebas para ambos modos. Se conserva la [licencia MIT original](LICENSE).
- **Distribución física.** Las [coordenadas de las teclas](internal/keylayout/key_coordinates.json) proceden del [proyecto de AULA F108 Pro Linux Contributors](https://github.com/fabiosilva974/Mecanical_Keyboard_AULA_108_Pro). Studio usa estas posiciones para dibujar el teclado y asociar los colores con cada LED. [Licencia MIT](LICENSE.aula-gui).
- **Intercambio de efectos.** El [adaptador KLX](internal/effects/keylux.go) usa el orden de LED del F75 documentado por [Keylux](https://github.com/SibteProf/keylux) de Sibte Hussain. La adaptación relaciona las teclas comunes de los dos modelos. [Licencia MIT](LICENSE.keylux).
- **Aplicación de escritorio.** La interfaz utiliza [Fyne](https://github.com/fyne-io/fyne). El paquete de Linux incluye en `licenses/` los avisos de las dependencias de Go que enlaza la aplicación.
- **Identidad visual.** AULA y su logotipo pertenecen a sus titulares. El icono procede de la aplicación del fabricante. Studio adapta el contraste para el tema oscuro. Este proyecto es comunitario.
- **Ejemplos de la pantalla.** [Autores, fuentes y condiciones de los GIF](examples/tft-gifs/README.md).
