<div align="center">

# 🐄 MooFetch

Descarga el material de tus cursos de Moodle desde la terminal.<br>
Eliges por nombre qué quieres y MooFetch lo baja en paralelo.

[![CI](https://img.shields.io/github/actions/workflow/status/sebasinmas/MooFetch/ci.yml?branch=main&label=CI)](https://github.com/sebasinmas/MooFetch/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/sebasinmas/MooFetch)](https://github.com/sebasinmas/MooFetch/releases/latest)
[![Descargas](https://img.shields.io/github/downloads/sebasinmas/MooFetch/total)](https://github.com/sebasinmas/MooFetch/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/sebasinmas/MooFetch)](https://go.dev)
[![Licencia MIT](https://img.shields.io/github/license/sebasinmas/MooFetch)](LICENSE)

<img src="docs/assets/demo.gif" alt="MooFetch en acción: inicio de sesión en el campus, elección de cursos, secciones y archivos por nombre, y descargas en paralelo" width="880">

*Demostración simulada (`moofetch --demo`): las mismas pantallas que la aplicación real, sin red ni credenciales.*

[Para qué sirve](#para-qué-sirve) · [Instalación](#instalación) · [Cómo usarlo](#cómo-usarlo) · [Scripts y pipelines](#scripts-y-pipelines) · [Privacidad](#privacidad) · [Para desarrolladores](#para-desarrolladores)

</div>

## Para qué sirve

Bajar uno por uno los archivos de un curso es lento. `wget` y `curl` no bastan por sí solos: el campus pide una sesión y, sin ella, entrega la página de inicio de sesión en vez del documento.

MooFetch inicia la sesión, te muestra los recursos por nombre y descarga los que elijas. Sirve para respaldar un curso completo o para cargarlo de una vez en una herramienta de estudio, como [NotebookLM](https://notebooklm.google.com).

Está probado contra el campus de la UFRO. En otros campus Moodle puede funcionar, pero no se ha verificado.

## Instalación

No necesitas instalar Go. Descarga el archivo de tu sistema; los enlaces apuntan a la última versión.

| Sistema | Descarga |
| :--- | :--- |
| Windows (64 bits, x86) | [`MooFetch-Windows.zip`](https://github.com/sebasinmas/MooFetch/releases/latest/download/MooFetch-Windows.zip) |
| Linux (x86-64) | [`MooFetch-Linux.tar.gz`](https://github.com/sebasinmas/MooFetch/releases/latest/download/MooFetch-Linux.tar.gz) |
| Mac (Intel o chip Apple) | [`MooFetch-Mac.zip`](https://github.com/sebasinmas/MooFetch/releases/latest/download/MooFetch-Mac.zip) |

Todas las versiones y sus notas están en [Releases](https://github.com/sebasinmas/MooFetch/releases).

<details>
<summary>Instalar en Windows</summary>

1. Descarga `MooFetch-Windows.zip` y descomprímelo (clic derecho, *Extraer todo*).
2. Abre PowerShell en esa carpeta y ejecuta `.\moofetch.exe --version`.
3. Para usarlo desde cualquier carpeta, mueve `moofetch.exe` a una carpeta de tu `PATH`, o agrega su carpeta a la variable `Path` en *Configuración, Sistema, Acerca de, Configuración avanzada del sistema, Variables de entorno*.

El binario no está firmado. Si SmartScreen avisa, elige *Más información* y *Ejecutar de todas formas*.

</details>

<details>
<summary>Instalar en Linux</summary>

```bash
curl -L -o MooFetch-Linux.tar.gz \
  https://github.com/sebasinmas/MooFetch/releases/latest/download/MooFetch-Linux.tar.gz
tar -xzf MooFetch-Linux.tar.gz moofetch
sudo mv moofetch /usr/local/bin/

moofetch --version
```

</details>

<details>
<summary>Instalar en Mac</summary>

El mismo archivo sirve para Mac Intel y para chip Apple.

```bash
curl -L -o MooFetch-Mac.zip \
  https://github.com/sebasinmas/MooFetch/releases/latest/download/MooFetch-Mac.zip
unzip MooFetch-Mac.zip moofetch
chmod +x moofetch
sudo mv moofetch /usr/local/bin/

moofetch --version
```

El binario no está firmado. Si lo bajaste con el navegador y el sistema lo bloquea, ejecuta `xattr -d com.apple.quarantine moofetch`.

</details>

<details>
<summary>Verificar la descarga (opcional)</summary>

Cada release incluye `checksums.txt` con el SHA-256 de los tres archivos. Descárgalo en la misma carpeta que el tuyo.

```bash
sha256sum -c checksums.txt --ignore-missing                # Linux
grep MooFetch-Mac.zip checksums.txt | shasum -a 256 -c -   # macOS
```

```powershell
# Windows: compara este valor con la línea de MooFetch-Windows.zip en checksums.txt
(Get-FileHash .\MooFetch-Windows.zip -Algorithm SHA256).Hash
```

</details>

Si prefieres compilarlo, ve a [Para desarrolladores](#para-desarrolladores).

## Cómo usarlo

Ejecuta el asistente indicando dónde guardar los archivos:

```bash
moofetch -o ./mi-curso
```

El asistente pide una decisión por pantalla:

1. Campus: eliges tu universidad o «Otra…» y escribes el dominio. Con `--uni ufro` o `--domain campus.miuniversidad.cl` esta pantalla se omite.
2. Cómo entrar: con tu usuario y contraseña del campus (por defecto) o con la cookie de tu navegador (`--auth cookie`).
3. Usuario y contraseña. La contraseña no se muestra. MooFetch inicia sesión una vez y conserva en memoria solo el token que entrega el campus.
4. Cursos: aparecen sin marcar. `Espacio` marca, `/` filtra y `Enter` confirma.
5. Secciones y archivos: por cada curso, todo viene marcado. `Espacio` desmarca, `Ctrl+A` alterna todos y `Enter` confirma.
6. Descarga: una barra por archivo y un resumen al final.

Los archivos quedan ordenados como en el campus (`curso/sección/archivo`, con las subcarpetas de cada carpeta de Moodle):

```text
mi-curso/
└── Estructuras de Datos/
    ├── 00 - General/
    │   └── Programa_Estructuras_de_Datos.pdf
    └── 01 - Listas enlazadas/
        ├── Clase_01_Introduccion_ED.pdf
        └── Guías/
            └── Guia_Listas_01.pdf
```

Por esta vía se descargan los recursos y las carpetas. Los archivos adjuntos a otras actividades, como páginas o tareas, aún no.

Si el acceso falla, el asistente te deja reintentar, usar la cookie o pegar los enlaces a mano. Si el campus no ofrece este acceso, pasa a la cookie. En campus con inicio de sesión único la contraseña puede ser rechazada: elige la cookie.

### Entrar con la cookie del navegador

Se usa con `--auth cookie` o eligiéndolo en el asistente.

1. Inicia sesión en tu campus con el navegador.
2. En el asistente, acepta que MooFetch busque la cookie. Si no la encuentra, puedes pegarla.
3. Pega la dirección de tu curso o de una sección de tu campus.
4. Elige los recursos por nombre. Todos vienen marcados.
5. Los archivos quedan directamente en la carpeta de salida.

Si dejas la dirección vacía, o la lectura falla, puedes pegar los enlaces a mano, uno por línea.

<details>
<summary>Cookie automática: navegadores y notas</summary>

MooFetch busca la cookie de tu campus en Chrome, Chromium, Edge, Opera, Brave y Firefox, y en Safari en macOS. La verificación manual navegador por navegador está pendiente; el detalle está en el [ADR 003](docs/adr/003-deteccion-automatica-de-token.md).

- En Windows, Chrome y Edge cifran sus cookies de una forma que MooFetch no puede leer. Usa Firefox, pega la cookie o entra con usuario y contraseña.
- Con Firefox, deja el navegador abierto con la sesión iniciada: `MoodleSession` es una cookie de sesión y Firefox la guarda en su respaldo de sesión.
- Si otro navegador tiene sus archivos en uso, ciérralo y vuelve a intentar.
- En Linux, el navegador puede pedir acceso a tu llavero de contraseñas.
- Sin el asistente, la cookie se toma en este orden: `--cookie`, el navegador (con `--uni` o `--domain`) y `MOODLE_SESSION`.

```bash
moofetch run --uni ufro -f urls.txt
moofetch run --domain campus.miuniversidad.cl -f urls.txt
```

</details>

<details>
<summary>No encuentra tu cookie: ejecuta el diagnóstico</summary>

```bash
moofetch doctor --uni ufro
```

Revisa cada navegador y perfil, y muestra una tabla con `Navegador | Perfil | Resultado | Estrategia | Detalle`. Al final resume cuántos tenían la cookie y sugiere qué probar.

- No imprime valores de cookies ni envía nada a ningún lado.
- Termina con código 0 aunque no encuentre la cookie.
- Si pides ayuda en un issue, pega la tabla. Revísala antes, por si un mensaje de error incluye parte de una ruta.

</details>

<details>
<summary>Cookie a mano</summary>

1. Inicia sesión en tu campus con el navegador.
2. Presiona `F12`, abre la pestaña *Red* (*Network*) y recarga con `F5`.
3. Pulsa cualquier recurso y busca la cabecera `Cookie` en las cabeceras de la solicitud.
4. Copia el valor de tu sesión, por ejemplo:

```text
MoodleSession=tu_token_aqui_123456
```

También aparece en *Almacenamiento* (*Application*), dentro de *Cookies*.

</details>

<details>
<summary>La pantalla se ve mal en Windows (restos de texto al usar las flechas)</summary>

Las consolas antiguas de Windows (cmd y el PowerShell clásico) a veces no borran bien lo que se redibuja. En Windows, MooFetch dibuja los formularios en una pantalla aparte y, en esas consolas, usa casillas ASCII. `moofetch doctor` muestra el modo detectado. Si aún ves restos, prueba estas variables (`1` activa, `0` desactiva):

```powershell
$env:MOOFETCH_ALTSCREEN = "1"   # formularios en pantalla alternativa
$env:MOOFETCH_ASCII = "1"       # casillas [x] y [ ], títulos sin la vaca
moofetch
```

`MOOFETCH_ASCII` no quita los emojis del resto de la aplicación. En Windows Terminal normalmente no hace falta nada. Si una combinación te arregla la pantalla, cuéntalo en un issue.

Al entrar con usuario y contraseña, las rutas largas se acortan para no superar el límite de Windows.

</details>

<details>
<summary>Probarlo sin cuenta ni red (<code>--demo</code>)</summary>

```bash
moofetch --demo -o /tmp/moofetch-demo
```

Recorre el asistente con un campus simulado: acepta cualquier usuario y contraseña, tiene tres cursos de ejemplo y también permite probar la opción de cookie. Los archivos descargados son de prueba.

</details>

## Scripts y pipelines

`run` y `scan` nunca preguntan nada. `moofetch` sin subcomando abre el asistente si la entrada es una terminal; si le llegan direcciones por tubería, las descarga sin preguntar.

El progreso es texto plano en `stderr` cuando usas `--headless` o cuando la entrada o la salida están redirigidas. `--headless` no desactiva el asistente.

```bash
# Listar los recursos de un curso (un enlace por línea) y descargarlos
moofetch scan "https://campusvirtual.ufro.cl/course/view.php?id=123" --uni ufro > urls.txt
moofetch run -f urls.txt --uni ufro -o ./apuntes

# Direcciones por tubería, con la cookie como bandera o variable de entorno
cat urls.txt | moofetch run -k "MoodleSession=abc123xyz"
export MOODLE_SESSION="MoodleSession=abc123xyz"
cat urls.txt | moofetch run -o ./apuntes -c 8

# Filtrar antes de descargar
grep "pdf" historial_campus.txt > urls_pdf.txt
moofetch run -f urls_pdf.txt --concurrency 6
```

La cookie se envía a las direcciones que le pases a `run` y a `scan`. Usa solo direcciones de tu campus.

`scan` pide las páginas de a una, con una pausa (`--delay`, 1,5 s por defecto), respeta `Retry-After`, no pide más de `--max-pages` (30) y se detiene si la sesión expiró. Los títulos van a `stderr`.

### Códigos de salida

<details>
<summary>Tabla de códigos y ejemplo</summary>

| Código | Significado |
| :---: | :--- |
| `0` | Las descargas terminaron bien. |
| `1` | Error general: red, disco u otro fallo en el lote. |
| `2` | Uso incorrecto: bandera desconocida, falta la cookie o no hay direcciones. |
| `77` | Sesión inválida o expirada. |
| `130` | Interrumpido (`Ctrl+C`, `SIGTERM`) o asistente cancelado. |

Hay casos conocidos en que el código no es el esperado; están en los [pendientes](docs/traceability.md#pendiente).

```bash
moofetch run -f urls.txt --headless
code=$?
case $code in
  0)   echo "Descargas completas." ;;
  77)  echo "La sesión expiró: renueva la cookie." ;;
  130) echo "Descarga interrumpida." ;;
  *)   echo "Error (código $code)." ;;
esac
```

</details>

<details>
<summary>Referencia de comandos, banderas y variables</summary>

| Comando | Qué hace |
| :--- | :--- |
| `moofetch` | Asistente interactivo. |
| `moofetch run` | Descarga una lista de direcciones sin preguntar. |
| `moofetch scan <url>` | Lista los recursos de una página del campus. |
| `moofetch doctor` | Diagnostica la lectura de la cookie del navegador. |
| `moofetch version` | Muestra versión, commit y fecha de compilación. |

| Bandera | Atajo | Por defecto | Descripción |
| :--- | :---: | :---: | :--- |
| `--output` | `-o` | `.` | Carpeta donde se guardan los archivos. |
| `--concurrency` | `-c` | `5` | Descargas simultáneas. |
| `--auth` | | `api` | Cómo entra el asistente: `api` (usuario y contraseña) o `cookie`. Otro valor termina con código 2. |
| `--cookie` | `-k` | | Cookie de sesión, para `run`, `scan` y la tubería. El asistente no la usa. |
| `--uni` | | | Universidad de la lista (por ejemplo `ufro`). |
| `--domain` | | | Dominio de tu Moodle. Tiene prioridad sobre `--uni`. |
| `--headless` | | | Progreso en texto plano a `stderr`. |
| `--log` | `-l` | | Archivo de registro para depurar. |
| `--demo` | `-d` | | Asistente y descargas simulados. |
| `--version` | `-v` | | Muestra la versión. |

`run` agrega `-u`/`--urls` (direcciones separadas por coma) y `-f`/`--file` (una por línea). Sin ellas, lee de `stdin`. `scan` agrega `--delay` y `--max-pages`. Los alias `--plain` (`--headless`) y `--logger` (`--log`) siguen funcionando.

| Variable | Efecto |
| :--- | :--- |
| `MOODLE_SESSION` | Cookie para `run`, `scan` y la tubería, si no se obtuvo de `--cookie` ni del navegador. |
| `NO_COLOR` | Si tiene cualquier valor, desactiva los colores. |
| `MOOFETCH_ALTSCREEN` | `1` o `0`: formularios en pantalla alternativa. Por defecto, solo en Windows. |
| `MOOFETCH_ASCII` | `1` o `0`: casillas ASCII y títulos del asistente sin la vaca. Por defecto, solo en la consola clásica de Windows. |

</details>

## Privacidad

- La contraseña se lee sin mostrarla, se usa una vez para pedir el token al campus por HTTPS y no se guarda ni se registra.
- El token y la cookie se usan desde la memoria del proceso. MooFetch no los guarda en archivos de configuración.
- Una excepción: si no puede leer directamente los archivos de Firefox, hace una copia temporal en una carpeta privada y la borra al terminar. Esa copia contiene cookies de otros sitios. Si el programa se interrumpe justo entonces, puede quedar en la carpeta temporal del sistema (`moofetch-cookies-*`).
- Al buscar en el navegador solo se toma la cookie del dominio de tu campus.
- El token se agrega a la dirección solo al hacer la petición. Las direcciones que ves en pantalla no lo incluyen.
- Con `--log`, las cookies y los tokens se ocultan. Aun así, revisa el archivo antes de compartirlo. Ejemplo:

```text
time=2026-12-11T02:39:48.421-03:00 level=INFO msg="Cookie de sesión: MoodleSession=abc***123 (len: 26)"
```

- Los nombres de archivos y carpetas se limpian para que no salgan de la carpeta de salida y sean válidos en Windows.

Usa MooFetch para respaldar material al que ya tienes acceso y respeta las políticas de tu institución.

## Estado y pendientes

Lo que falta y lo que está hecho está en [docs/traceability.md](docs/traceability.md).

## Para desarrolladores

El núcleo (orquestación y dominio) está separado de la interfaz y de los plugins de descarga. El detalle está en [docs/architecture.md](docs/architecture.md) y las decisiones en [docs/adr/](docs/adr/).

<details>
<summary>Compilar desde el código</summary>

Necesitas Go 1.24.2 o superior.

```bash
git clone https://github.com/sebasinmas/MooFetch.git
cd MooFetch

# Compilar con versión, commit y fecha, como en las releases
VERSION=$(git describe --tags --always)
go build -ldflags "-s -w \
  -X main.Version=${VERSION#v} \
  -X main.Commit=$(git rev-parse --short HEAD) \
  -X main.BuildDate=$(date +%Y-%m-%d)" \
  -o bin/moofetch ./cmd/moofetch

./bin/moofetch --version
```

Antes de proponer cambios:

```bash
gofmt -l .            # no debe imprimir nada
golangci-lint run
go test -race ./...
```

El flujo de ramas, CI y releases está en [docs/workflow.md](docs/workflow.md).

</details>

## Contribuir

Puedes reportar fallos, proponer mejoras o adaptar MooFetch al campus de tu universidad. Abre el Pull Request hacia `develop` con un título convencional (`feat: …`, `fix: …`). Las reglas están en [CONTRIBUTING.md](CONTRIBUTING.md): de ese título salen las notas de cada versión.

## Licencia

MIT. Ver [`LICENSE`](LICENSE).

---

<div align="center">

Si te sirvió, puedes [invitarle un completo a SebaSinMas](https://ko-fi.com/sebasinmas).

</div>
