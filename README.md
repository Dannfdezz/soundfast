<img src="logo.webp" width="88" alt="SoundFast">

# SoundFast by CUELLO

Personalización de Spotify de escritorio para Windows x64 basada en [Spicetify](https://github.com/spicetify/cli/tree/v2.46.7).

[Descargar SoundFast.exe](https://github.com/Dannfdezz/soundfast/releases/latest/download/SoundFast.exe) · [Versiones](https://github.com/Dannfdezz/soundfast/releases) · [Compilación de Windows](https://github.com/Dannfdezz/soundfast/actions/workflows/soundfast.yml)

## Primer inicio

1. Instala [Spotify de escritorio](https://www.spotify.com/es/download/windows/) desde su web. La edición de Microsoft Store y las instalaciones modificadas quedan fuera de esta versión.
2. Inicia sesión en Spotify y ciérralo también en la bandeja del sistema.
3. Ejecuta SoundFast.exe sin privilegios de administrador y confirma los cambios. La personalización también se verá al abrir Spotify desde su acceso habitual.

## Dentro del reproductor

- La biblioteca, el buscador y la cola usan tu sesión habitual. Pulsa el icono de la cola para desplegarla.
- El botón de barras abre el ecualizador nativo en los ajustes de Spotify. Si la sección no se encuentra automáticamente, búscala en Reproducción.
- Desde SoundFast puedes elegir el color de acento, alternar la densidad y teñir la barra inferior según la carátula.
- El filtro experimental solicita desactivar la publicidad local y oculta banners. Su eficacia depende de la versión y puede variar. No cambia tu plan ni elimina promociones grabadas dentro de un episodio.

## Restauración y actualizaciones

Abre SoundFast.exe manteniendo pulsada Mayús para restaurar la interfaz original. La copia y el registro de instalación se guardan en `%APPDATA%\SoundFast`. Si Spotify recupera la interfaz original al actualizarse, vuelve a ejecutar SoundFast.

Al iniciar desde SoundFast, el lanzador comprueba en GitHub si hay un paquete de interfaz firmado más reciente. Tras una consulta válida espera 24 horas. Pide confirmación para aplicarlo sin sustituir el ejecutable. También puedes arrastrar un archivo .sfu firmado sobre SoundFast.exe. Cambiar el motor o el lanzador requiere otra compilación.

## Desarrollo

El flujo de Windows descarga una versión fija de Spicetify, verifica el SHA-256, incorpora el icono, prueba el instalador con datos simulados y publica los archivos en Releases. La clave privada se conserva fuera del repositorio. La firma de los paquetes es independiente de Authenticode. El ejecutable de Windows no lleva firma de editor.

Proyecto independiente de CUELLO sin afiliación con Spotify ni Spotifast. El cliente de Spotify se instala por separado. Spicetify se incluye sin modificar bajo su [licencia](LICENSE-Spicetify.txt). [Código fuente de Spicetify](https://github.com/spicetify/cli/archive/refs/tags/v2.46.7.tar.gz).
