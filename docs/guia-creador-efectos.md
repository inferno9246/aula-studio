# Guía del creador de efectos · AULA F108 Pro

Esta guía corresponde a AULA Studio para Linux. La pestaña **Crear** permite diseñar iluminación RGB de las teclas con 25 tipos de capa y 34 plantillas editables. Los 19 efectos de firmware y el modo apagado se seleccionan desde **Iluminación**.

## 1. Conectar y abrir el editor

Ejecuta este comando desde el proyecto.

```bash
go run ./cmd/f108-desktop
```

Abre **Crear**. El botón **Guía** del lienzo resume los controles principales. Puedes diseñar, editar y guardar proyectos localmente. El modo se detecta automáticamente y determina las operaciones disponibles en el teclado.

| Operación | Cable directo | 2.4 GHz |
| --- | --- | --- |
| Diseñar, visualizar y guardar el proyecto | Sí | Sí |
| Guardar un fotograma RGB en el Aula | Sí | Sí |
| Reproducir efectos propios animados o interactivos | RGB en directo | Versión nativa del firmware para generadores compatibles, o adaptación por 21 bandas |
| Efectos nativos del firmware y Música | Sí | Sí |
| Cargar animaciones a la pantalla TFT | Sí | Pestaña oculta |

### Reproducir desde la biblioteca

Abre **Iluminación → Biblioteca de efectos** o **Crear → Biblioteca de efectos**. Para comparar las conexiones, elige **Visor turquesa**.

- **Guardar una animación en el Aula por USB o 2.4 GHz.** Activa **Usar animación del teclado**. El título de la vista previa identifica el modo del Aula. Puedes elegir otro en el desplegable. Pulsa **Guardar efecto en el Aula** para sustituir la iluminación activa. El teclado ejecuta ese modo por su cuenta. Las 34 plantillas se adaptan a los 19 efectos disponibles del firmware, por lo que varias comparten el mismo movimiento. Las zonas, capas y paletas personalizadas se conservan en el proyecto de Studio.
- **2.4 GHz · bandas.** Desmarca la opción nativa para ver la adaptación por 21 bandas. Elige una paleta y pulsa **Reproducir por bandas**. La vista previa estima la respuesta del receptor. Los puntos brillantes y los cambios de tono se traducen a alturas. Esta adaptación pierde la fila exacta de cada píxel y los colores individuales.
- **Cable.** Desmarca **Usar animación del teclado** y pulsa **Reproducir en el Aula** para transmitir los fotogramas RGB completos por tecla.
- **Proyectos propios.** En **Crear**, el botón de bandas permite elegir la alternativa nativa cuando hay una capa de movimiento compatible. La versión nativa usa el movimiento de la capa animada superior y lo extiende al teclado completo. Las 34 plantillas incluyen una variante. Si necesitas conservar una zona, guarda un fotograma RGB o usa la transmisión por cable. Una animación por fotogramas, una región de teclas o la combinación de varias capas se conservan para la reproducción RGB completa por USB.

**Guardar fotograma en el Aula** conserva un solo mapa RGB, incluso si el proyecto está animado. Los efectos estáticos ofrecen esa acción directamente. Los efectos de pulsación necesitan eventos de teclas reales para reaccionar. La opción de pulsaciones en segundo plano se activa desde Crear.

Pulsa **A la bandeja** para mantener la animación en ejecución mientras usas otra aplicación. Para detenerla, usa **Detener efecto** en el menú del logo de AULA o el botón de parada en Iluminación. Salir de Studio finaliza la transmisión.

## 2. Primer efecto en cinco minutos

1. Pulsa **Biblioteca de efectos** y elige **Cyberpunk nocturno**. La biblioteca muestra una vista previa de cada plantilla.
2. Pulsa **Abrir en Crear**. Cambia el nombre del proyecto, por ejemplo, a «Cyberpunk personal».
3. Selecciona una capa en la columna izquierda. Cambia Color A, Color B, velocidad y dirección en el inspector. Los controles dependen del tipo de capa.
4. Pulsa **Guardar** para conservarlo en la biblioteca de efectos propios. Puedes volver a abrirlo desde **Efectos guardados**.
5. Con cable, pulsa **Reproducir al Aula** para ver la animación en el teclado real. Pulsa **Detener reproducción** para volver a la iluminación aplicada anteriormente. Con el receptor, pausa la vista previa en el aspecto que te guste y pulsa **Guardar fotograma en el Aula**.

Para recuperar el arcoíris que sale del centro, ve a **Iluminación → Onda central → Aplicar al teclado**. El acceso rápido selecciona el modo 9 multicolor con brillo 5 y velocidad 3. En 2.4 GHz comprobamos que el barrido continúa con Studio cerrado y vuelve al encender el teclado tras diez segundos apagado. Puedes cambiarlo por cable o con el receptor.

La vista previa usa muestras RGB del Aula en 15 modos. Studio estima los ajustes de velocidad, dirección y color distintos de la captura, y simula las pulsaciones de los efectos interactivos. Por cable puedes comparar la animación aplicada con el RGB en vivo del teclado. Para guardar un fotograma fijo de la plantilla, desmarca **Usar animación del teclado** y elige **Guardar fotograma en el Aula**.

### Bandas opcionales en 2.4 GHz

1. Abre una plantilla con variaciones de intensidad: Visor turquesa, Lluvia de neón o Cometa solar.
2. Pulsa **Reproducir · 2.4 GHz** y elige una paleta. La intensidad de cada columna se convierte en una altura de 0 a 5.
3. El lienzo muestra una aproximación de las bandas que recibe el teclado. Las variaciones de color con brillo constante pueden producir alturas constantes. Conserva el proyecto RGB para reproducirlo íntegro por cable.
4. Pulsa **Detener animación por bandas** para recuperar la iluminación guardada anteriormente en Studio (o el efecto 1 si todavía no hay registro).

La reproducción usa mensajes temporales del protocolo de música sin grabar un mapa RGB en cada cuadro. El modo está disponible en Crear, Biblioteca y activación manual de Perfiles. En Perfiles puedes elegir la reproducción automática por 2.4 GHz para cada animación.

En Bluetooth se mantiene la edición y guardado local. La configuración del teclado requiere cable o receptor.

## 3. Entender las capas

Una capa es una fuente de color con su propia selección de teclas. Las capas se dibujan en el orden de la lista, de arriba hacia abajo. Las que aparecen después se mezclan sobre las anteriores. Puedes añadir hasta 24, ocultarlas, duplicarlas, cambiar su orden y eliminarlas. El proyecto siempre conserva al menos una capa.

### Ejemplo para un juego FPS

| Orden en la lista | Tipo de capa | Configuración de ejemplo |
| --- | --- | --- |
| 1 | Color fijo | Todas las teclas, azul oscuro `#09182F`. |
| 2 | Color fijo | Solo WASD, verde `#49DA9D`. |
| 3 | Ondas al pulsar | Todas las teclas, cian `#78DFFF` y violeta `#564ED3`; mezcla Sumar luz y desvanecimiento 2,5 s. |
| 4 | Barrido luminoso | Fila de funciones, color ámbar `#F4AA42`, sin fondo, opacidad 35 %. |

Para montarlo desde cero, pulsa **Nuevo**, cambia la capa inicial a Color fijo y ajusta su color. Añade las demás con el selector de tipos y **Añadir**. En cada capa, selecciona las teclas correspondientes y modifica los parámetros. Los índices de la lista controlan el orden de mezcla.

### Paletas multicolor

En el inspector de capa, usa **Modo de color** para elegir los colores originales, Arcoíris o Paleta multicolor. **Editar colores de la paleta** permite configurar entre dos y ocho colores con el selector HSV/HEX. Los generadores interpolan los tonos a lo largo de las teclas y del movimiento, manteniendo las opciones de fondo y mezcla. Los fotogramas pintados conservan sus colores explícitos.

### Mezclas y transparencia

- **Normal** combina la capa superior con el resultado anterior según su opacidad.
- **Sumar luz** suma los canales RGB. Es apropiada para halos y reflejos.
- **Trama (screen)** aclara de manera gradual y reduce la saturación de las zonas brillantes frente a la suma directa.
- **Multiplicar** oscurece o colorea lo que ya hay debajo.
- **Máximo** conserva el canal más intenso de cada color.
- **Sin fondo (transparente)** deja que se vea la iluminación de capas anteriores en las zonas de poca intensidad. En una capa de fotogramas, las teclas sin pintura dejan pasar las inferiores. Una tecla pintada de negro sigue siendo negra con mezcla Normal y opacidad completa.

Por ejemplo, añade **Cometa oscilante** sobre una base azul, activa **Sin fondo**, selecciona cian como Color A y baja la opacidad a 70 %. El cometa recorrerá las teclas sin cubrir por completo la base.

## 4. Seleccionar y pintar teclas

En el lienzo, activa **Seleccionar**. Los contornos indican las teclas incluidas en la capa actual.

- **Todas**, **Ninguna** e **Invertir** modifican la máscara de la capa.
- Clic izquierdo incluye una tecla y clic derecho la excluye.
- Con **Fila** o **Columna**, el clic afecta el grupo correspondiente.
- Con **Área**, arrastra un rectángulo para incluir las teclas encerradas por sus centros; **Área (quitar)** las excluye.
- El selector de regiones permite elegir directamente WASD, flechas, numérico, filas y bloque alfanumérico.

Recuerda seleccionar **Ninguna** antes de crear un efecto para una zona específica. Si la capa está configurada para todas las teclas, ya estarán incluidas.

Para pintar colores manuales, elige una capa de **Fotogramas clave** y activa **Pintar**. El clic izquierdo aplica el pincel A a la tecla seleccionada y el derecho borra la pintura. Si la capa tiene fondo transparente, borrar revela las capas inferiores. Usa Rellenar para pintar todas las teclas de la máscara, Degradado para distribuir los colores de los pinceles A/B y Copiar cuadro/Pegar para reutilizar un fotograma.

## 5. Crear tu propia animación con fotogramas

Puedes crear una transición personalizada de cuatro segundos con estos pasos.

1. Crea una capa **Fotogramas clave** y ajusta la duración del proyecto a 4 s. Selecciona las teclas deseadas.
2. Con el primer fotograma en 0 s, activa Pintar y usa Rellenar con `#2A78DA`.
3. Mueve el cursor de la línea de tiempo a 2 s y pulsa **Añadir fotograma**. Pinta el segundo con `#A84CE0`.
4. Selecciona la interpolación **Suave** en los fotogramas. Reproduce la vista previa y observa la transición y el regreso al primer cuadro cuando se repite el bucle.
5. Puedes seleccionar los tiempos de los fotogramas desde sus marcas, ajustar su instante en el inspector y copiar, pegar o eliminar cuadros. Los tiempos deben quedar separados al menos 0,25 s y dentro de la duración de 2 a 30 s.

Si prefieres comenzar desde un efecto generado, pulsa **Convertir en fotogramas** en una capa de movimiento compatible. Se generará una secuencia de colores editable en la que podrás retocar teclas individuales. La conversión conserva el resultado de esa capa y su transparencia. Las reacciones a pulsaciones requieren el estado en vivo del teclado.

## 6. Crear un efecto interactivo

1. Añade una capa **Luz al pulsar**, **Halo al pulsar**, **Estela al pulsar** u **Ondas al pulsar** sobre un fondo fijo o transparente.
2. Ajusta los colores, la anchura y el desvanecimiento según el tipo. Prueba poco a poco con una mezcla Sumar luz o Trama.
3. Selecciona **Probar pulsaciones** y pulsa teclas del dibujo o del teclado mientras la ventana tiene el foco y ningún campo de texto lo captura.
4. Para reaccionar a pulsaciones mientras usas otras aplicaciones, activa voluntariamente **Teclas del Aula en segundo plano**. El monitor lee los eventos del Aula sin bloquear su escritura. El estado de esta lectura aparece debajo del lienzo.
5. Usa cable directo para reproducir la respuesta al instante en el teclado. Puedes conservar un fotograma como mapa estático cuando estás en 2.4 GHz.

## 7. Importación y exportación

| Archivo | Cómo se usa |
| --- | --- |
| `.json` nativo | **Importar efecto** y **Exportar efecto**. Conserva el proyecto completo, incluidas capas, zonas, transparencia, fotogramas y reactividad. Es el formato recomendado para conservar tus creaciones. |
| `.png`, `.jpg`, `.jpeg` | **Imagen / GIF…**. El color se muestrea sobre la geometría de las teclas y se genera una capa de fotogramas editable. |
| `.gif` | **Imagen / GIF…**. Los fotogramas se convierten en una animación de luz suave de 2 a 30 s. Las imágenes animadas muy rápidas se muestrean con menor frecuencia y se interpolan. |
| `.klx` | Intercambio opcional de animaciones con Keylux F75, con correspondencia de las teclas compartidas. |

Por ejemplo, importa un PNG apaisado con un degradado violeta y turquesa. El mapa se adapta a las teclas, sin necesidad de ajustar sus posiciones a mano. Guarda el efecto como JSON para seguir editándolo o envíalo como fotograma estático. Para un GIF de aurora, importa la animación, revisa la vista previa y usa la reproducción por cable.

La pantalla TFT es una función independiente. Abre **Pantalla** por cable, selecciona un GIF de 240 × 135 píxeles y hasta 141 fotogramas, inspecciona su vista previa, pulsa **Cargar GIF al Aula…** y confirma el reemplazo cuando estés conforme. Después de cada carga confirmada, Studio conserva una copia exacta del GIF original. Usa **Abrir última carga** para recuperarla y previsualizarla, o **Exportar GIF guardado…** para escribir un archivo en tu PC. Si un controlador externo reemplaza la animación, esta copia sigue siendo la correspondiente al último envío confirmado por Studio. La lectura directa de la memoria de pantalla del firmware todavía no está verificada.

## 8. Crear un perfil para una aplicación

1. Termina de configurar el efecto y pulsa **Crear perfil de este efecto**.
2. Define un nombre y la etiqueta de aplicación o juego, por ejemplo «FPS táctico» y «Counter-Strike».
3. Guarda el perfil y elige, si lo deseas, sus asignaciones específicas y macros en **Teclas y macros**.
4. Usa **Activar iluminación** para aplicar el efecto. Cuando estás en 2.4 GHz y el perfil usa una animación propia, aparece **Aplicar fotograma estático**.
5. Aplica las teclas y macros del perfil con la acción explícita **Aplicar teclas del perfil…**. Requiere confirmar los cambios.
6. Para modificar un efecto propio ya asociado a un perfil, abre **Luz → Editar efecto en Crear**. El editor indica el perfil destino. Pulsa **Guardar en perfil** para guardar la composición y regresar a Perfiles; las reglas de detección y las asignaciones del perfil se conservan. En Fortnite, selecciona la capa «Ambiente cromático» y desmarca **Capa visible** para iluminar exclusivamente las zonas de juego.

### Activación automática en Niri

1. Selecciona el perfil **Fortnite** incluido en la biblioteca o crea otro.
2. Abre su pestaña **Detección** y pulsa **Elegir aplicación…**. La lista distingue ventanas detectadas en ejecución y aplicaciones instaladas con un identificador pendiente de comprobar. Abre la aplicación si aún no aparece como detectada y pulsa Actualizar lista.
3. Selecciona la aplicación para guardar su ID. Si usas Fortnite en un navegador, elige el navegador en ejecución y añade `Fortnite` en el filtro opcional de título de ventana. Comprueba que el estado indique que la ventana coincide.
4. Activa **Activar iluminación automáticamente** en el perfil y pulsa Guardar perfil.
5. Activa el interruptor global **Detección automática**. Puedes elegir un perfil predeterminado o **Restaurar luz anterior** al salir de las aplicaciones asociadas.

El monitor utiliza el IPC de Niri y espera 650 ms al estabilizarse el foco. Solo aplica una vez el perfil correspondiente, por conexión y configuración. Por USB se reproducen animaciones RGB completas. En **Perfiles → Iluminación del perfil → Efecto propio → Al detectar la aplicación · 2.4 GHz** elige **Fotograma RGB estático** o una de las siete paletas de bandas. Guarda el perfil. Los perfiles anteriores conservan la opción estática hasta que elijas una paleta. Las acciones manuales de iluminación tienen prioridad hasta otro cambio de perfil. Las asignaciones de teclas y macros se aplican mediante confirmación explícita. El perfil Fortnite incluye zonas de iluminación para movimiento, interacción/construcción e inventario. Su ID sugerido debe comprobarse en una ventana real del juego, o configurar un navegador y filtro de título si se utiliza la versión en la nube. [IPC de Niri](https://github.com/niri-wm/niri/wiki/ipc).

## 9. Familias de efectos recomendadas

| Objetivo | Plantillas para comenzar |
| --- | --- |
| Ambiente tranquilo | Aurora boreal, Niebla polar, Costa de medianoche. |
| Colores cálidos | Brasas de cobre, Cometa solar, Pulso de ámbar. |
| Movimiento | Vórtice violeta, Órbita lunar, Interferencia cristalina. |
| FPS y juegos | Arena táctica, WASD animado, Halo interactivo. |
| Multicapa | Cyberpunk nocturno, Jardín bioluminiscente, Observatorio. |

La interfaz de Crear tiene una vista previa local continua, deshacer/rehacer y controles de mezcla. Guarda las variantes que quieras conservar con nombres distintos, para comparar y compartir tus proyectos con su geometría completa F108.
