# Arquitectura de MooFetch 🐄 (antes GoDownloader)

Documento de referencia técnica sobre la arquitectura modular, el flujo de dependencias y las pautas de extensibilidad del proyecto `MooFetch` (binario `moofetch`).

---

## 1. Resumen Ejecutivo y Visión General

`MooFetch` está estructurado bajo un patrón de **Monolito Modular con Microkernel Estático** inspirado en la **Arquitectura Hexagonal (Puertos y Adaptadores)**.

El objetivo central de la arquitectura es mantener el **motor de descargas (Kernel y Dominio) estrictamente desacoplado de las interfaces de usuario** (TUI interactivo, modos por tuberías POSIX, futuras extensiones de navegador y aplicaciones de escritorio).

### Principios Rectores:
1. **Unidireccionalidad de Dependencias (DAG):** Las dependencias en tiempo de compilación fluyen hacia adentro (hacia el núcleo del dominio). No existen ciclos de importación ni dependencias cruzadas entre adaptadores.
2. **Inversión de Control (IoC):** El punto de entrada (`cmd/`) actúa como *Composition Root*, orquestando la inyección de dependencias (`plugins`, `logger`, configuración) hacia el `kernel`.
3. **Consumer-Driven Interfaces:** En estricto apego a la filosofía de Go (*"Accept interfaces, return structs"*), las interfaces pertenecen al consumidor (quien las invoca), no al productor.
4. **Flujo de Eventos Reactivo:** La comunicación entre el motor y la capa de presentación se realiza mediante callbacks funcionales y eventos atómicos inmutables, garantizando la seguridad en entornos concurrentes.

---

## 2. Diagrama de Dependencias y Topología del Sistema

El siguiente diagrama modela la relación entre los paquetes actuales y los puntos de extensión futuros:

```mermaid
graph TD
    %% -------------------------------------------------------------
    %% CAPA DE PRESENTACIÓN / CLIENTES (DRIVING ADAPTERS / DRIVERS)
    %% -------------------------------------------------------------
    subgraph Clients ["1. Driving Adapters & Entrypoints (cmd/)"]
        CMD_CLI["cmd/moofetch<br/><b>CLI & Composition Root</b><br/>(Cobra, DI, Flags, POSIX Exits)"]
        CMD_GUI["cmd/moofetch-gui<br/><i>[Futuro]</i> <b>Wails Desktop App</b><br/>(React/Svelte + WebView)"]
        CMD_DAEMON["cmd/moofetch-daemon<br/><i>[Futuro]</i> <b>Extension IPC Daemon</b><br/>(Native Messaging / WebSocket)"]
    end

    subgraph UI ["2. Terminal UI Layer (internal/tui)"]
        TUI_TEA["internal/tui<br/><b>Bubble Tea / Lipgloss</b><br/>(Interactive Form, Splash & Progress Card)"]
        TUI_HEADLESS["internal/tui (Headless)<br/><b>Stream Writer</b><br/>(POSIX Pipes / stderr)"]
    end

    %% -------------------------------------------------------------
    %% CAPA CENTRAL / MOTOR (HEXAGONAL CORE / KERNEL)
    %% -------------------------------------------------------------
    subgraph Engine ["3. Application Core & Orchestration (internal/)"]
        KERNEL["internal/kernel<br/><b>Static Microkernel</b><br/>(Worker Pool, Dispatcher, Registry)"]
        DOMAIN["internal/domain<br/><b>Domain Primitives</b><br/>(Task, Result, Event, Domain Errors)"]
    end

    %% -------------------------------------------------------------
    %% CAPA DE ADAPTADORES DE INFRAESTRUCTURA (DRIVEN ADAPTERS)
    %% -------------------------------------------------------------
    subgraph Plugins ["4. Driven Adapters (internal/plugins/)"]
        PLUG_MOODLE["internal/plugins/moodle<br/><b>Moodle LMS Downloader</b><br/>(API móvil, HTTP, 303 Redirects, Atomic .part)"]
        PLUG_DEMO["internal/plugins/demo<br/><b>Demo Plugin</b><br/>(Showcase Simulator & Mocking)"]
    end

    subgraph Auth ["4b. Detección de Token (internal/auth)"]
        AUTH["internal/auth<br/><b>CookieProvider (puerto) + Catálogo de Universidades</b><br/>(adaptador kooky: Chrome/Chromium/Edge/Opera/Brave; Safari en macOS y Firefox ver nota)"]
    end

    subgraph CrossCutting ["5. Soporte Transversal"]
        LOGGER["internal/logger<br/><b>Structured Logging</b><br/>(log/slog, Redacted Secrets)"]
    end

    %% -------------------------------------------------------------
    %% FLUJO DE IMPORTACIONES (Compile-Time Dependencies)
    %% -------------------------------------------------------------
    CMD_CLI --> TUI_TEA
    CMD_CLI --> TUI_HEADLESS
    CMD_CLI --> KERNEL
    CMD_CLI --> PLUG_MOODLE
    CMD_CLI --> PLUG_DEMO
    CMD_CLI --> LOGGER
    CMD_CLI --> AUTH

    CMD_GUI -.-> KERNEL
    CMD_GUI -.-> PLUG_MOODLE
    CMD_GUI -.-> LOGGER

    CMD_DAEMON -.-> KERNEL
    CMD_DAEMON -.-> PLUG_MOODLE

    %% UI -> Engine (Sólo consume Eventos y Tipos de Tareas)
    TUI_TEA --> KERNEL
    TUI_TEA --> DOMAIN
    TUI_HEADLESS --> KERNEL
    TUI_HEADLESS --> DOMAIN

    %% Plugins -> Domain & Logger (NO conocen el Kernel ni la UI)
    PLUG_MOODLE --> DOMAIN
    PLUG_MOODLE --> LOGGER
    PLUG_DEMO --> DOMAIN
    PLUG_DEMO --> LOGGER

    %% Kernel -> Domain & Logger
    KERNEL --> DOMAIN
    KERNEL --> LOGGER

    %% Estilos
    classDef entry fill:#2A1B4E,stroke:#7D56F4,stroke-width:2px,color:#fff;
    classDef ui fill:#1E293B,stroke:#38BDF8,stroke-width:2px,color:#fff;
    classDef core fill:#0F172A,stroke:#10B981,stroke-width:2px,color:#fff;
    classDef plugin fill:#1E1E2E,stroke:#F59E0B,stroke-width:2px,color:#fff;
    classDef cross fill:#27272A,stroke:#71717A,stroke-width:1px,color:#fff;

    class CMD_CLI,CMD_GUI,CMD_DAEMON entry;
    class TUI_TEA,TUI_HEADLESS ui;
    class KERNEL,DOMAIN core;
    class PLUG_MOODLE,PLUG_DEMO plugin;
    class LOGGER cross;
    class AUTH plugin;
```

---

## 3. Análisis de Capas y Flujo de Datos

### 3.1. Composition Root (`cmd/moofetch`)
- Es el único componente con visibilidad global de todos los paquetes.
- Configura flags POSIX mediante `spf13/cobra`.
- Abre el asistente si `stdin` es una terminal. Muestra el progreso en texto plano si se usa `--headless` o si `stdin` o `stdout` no son una terminal.
- Instancia y registra los plugins concretos en el `Registry`.
- Inicializa el `Kernel` y delega la ejecución a la interfaz adecuada (`tui.RunProgressUI` o `tui.RunHeadlessProgress`).
- Mapea errores de dominio a códigos de salida POSIX estándar (`0`, `1`, `2`, `77`, `130`).

### 3.2. Microkernel y Orquestación (`internal/kernel`)
- **Agnóstico de presentación y de transporte:** No tiene dependencias de terminal (`bubbletea`, `lipgloss`), I/O estándar, ni clientes HTTP concretos.
- **Worker Pool Acotado:** Implementa un semáforo basado en canales (`chan struct{}`) para limitar estrictamente la concurrencia máxima a nivel de goroutine.
- **Dispatcher & Registry:** Resuelve la URL contra los plugins registrados mediante el método `CanHandle(url)`.
- **Circuit Breaker de Autenticación:** Detecta errores no recuperables (`domain.FatalAuthError` o `domain.ErrAuthenticationFailed`) y cancela inmediatamente el contexto del lote completo para proteger la cuenta del usuario de bloqueos por reintentos masivos.

### 3.3. Dominio (`internal/domain`)
- Contiene los modelos puros y tipos de valor sin lógica externa:
  - `Task`: Parámetros de una unidad individual de descarga.
  - `Result`: Resultado final, bytes transferidos y posibles errores.
  - `Event` / `EventType`: Notificaciones atómicas de transición de estado.
  - `ProgressUpdate`: Estructura para telemetría de streaming.
  - `ErrAuthenticationFailed` e interfaz `FatalAuthError`.

### 3.4. Adaptadores de Descarga (`internal/plugins/*`)
- Implementan el contrato esperado por el Kernel para plataformas específicas.
- `moodle`: Resuelve descargas autenticadas con token de la API móvil ([ADR 006](adr/006-autenticacion-api-movil.md)) o con cookies, escanea páginas del curso ([ADR 005](adr/005-scan-de-recursos.md)), gestión de redirecciones HTTP 303, timeouts de inactividad (30 s) y persistencia atómica mediante archivos temporales `.moofetch.part`: una descarga fallida no borra el archivo anterior, y un `.pdf` que no empieza con `%PDF-` se rechaza.
- `demo`: Simulación determinista con fluctuaciones de latencia y tamaños de archivo para showcases y pruebas automatizadas.
- **Totalmente desacoplados entre sí y de la UI.**

### 3.5. Detección de Token (`internal/auth`) — ver ADR 003
- Puerto consumer-driven `CookieProvider{ Find(ctx, domain) (string, error) }` y catálogo de universidades (`ufro` → `campusvirtual.ufro.cl`, más opción de dominio personalizado).
- Adaptador concreto basado en `github.com/browserutils/kooky` que lee la cookie `MoodleSession` del dominio desde los navegadores locales.
- Cobertura real de kooky (`browser/all`): Chrome, Chromium, Edge, Opera y Brave, además de Safari (solo macOS) y Firefox. Opera, Brave y Safari están registrados pero **sin verificar manualmente**; tampoco hay verificación manual de Chrome y Edge. La matriz completa está en el [ADR 003](adr/003-deteccion-automatica-de-token.md#5-matriz-de-soporte-y-verificación-por-navegador).
- **Firefox:** `MoodleSession` es una cookie de sesión y Firefox no la guarda en `cookies.sqlite` (que es lo que lee kooky); vive en `sessionstore-backups/recovery.jsonlz4`. `internal/auth/firefox.go` lee ese respaldo; falta la verificación manual (TR-019).
- El texto de consentimiento del TUI (`internal/tui/authstep.go`) lista todos los navegadores que busca kooky.
- **No** importa `kernel` ni `tui`. El Composition Root (`cmd/moofetch`) lo cablea y entrega el resultado al formulario o al modo headless.
- `moofetch doctor` revisa cada almacén de cookies por separado e informa por qué no se encontró la sesión (TR-029).
- Flujo interactivo con cookie (TR-018): **splash con el logo** → seleccionar universidad → consentimiento (una decisión por pantalla) → búsqueda en el navegador → cookie manual (solo si no se detectó) → URL de la página del curso → `Scan` (inyectado en `AuthOptions`, `internal/tui/scanstep.go`) → selección de recursos por nombre, todos marcados. El formulario de enlaces pegados a mano queda como alternativa (URL vacía o escaneo fallido). `--demo` recorre el asistente completo con un campus simulado (TR-026). El splash y el formulario de campus/consentimiento corren en un mismo programa Bubble Tea; el formulario de cookie/URLs va aparte, sin repetir el logo. La cookie no se registra sin ofuscar ni se guarda; la excepción es la copia temporal que `internal/auth` hace de un archivo de Firefox cuando no puede leerlo directamente (se borra al terminar, aunque una interrupción puede dejarla).

### 3.6. Capa de Presentación de Terminal (`internal/tui`)
- Centraliza toda la interacción con el usuario en terminal:
  - Formulario interactivo con `huh`.
  - Pantalla splash con la identidad MooFetch (vaca 🐄 en banner, formulario y tarjeta de progreso); se muestra primero, antes del paso de campus/consentimiento.
  - **Entrada por la API móvil ([ADR 006](adr/006-autenticacion-api-movil.md)):** tras el campus, la pantalla «¿Cómo quieres entrar?» (usuario y contraseña, por defecto, o cookie del navegador) y, en la ruta de usuario y contraseña, credenciales (contraseña enmascarada) → spinner «Iniciando sesión…» → **cursos** (ninguno marcado, al menos uno) → por cada curso, **secciones** y **archivos** (todo marcado, solo nombres y tamaños, nunca URLs; `internal/tui/apistep.go`). El comportamiento llega por `AuthOptions.Login`/`Courses`/`Contents` y `cmd/moofetch/api.go` adapta `moodle.MobileAPI` a los tipos de `tui`, que no importa `moodle`. El resultado (`FormData.Token` + `FormData.Items`, cada una con su subcarpeta `curso/NN - sección/…` saneada por `safeDirName`) se convierte en `domain.Task` con el token en `Task.Token`, nunca en la URL. Credenciales inválidas, API no disponible o token vencido llevan a reintentar, a la cookie o al pegado manual.
  - Vista reactiva de progreso en tarjeta con Bubble Tea (`tea.Model`) y Lipgloss (soporte `NO_COLOR` y paletas adaptativas).
  - Ejecución en texto plano headless para tuberías Unix (`RunHeadlessProgress`).

---

## 4. Estrategia de Extensibilidad (Future-Proofing)

La separación en capas permite soportar múltiples consumidores sin alterar el código del motor ni de los plugins:

### 4.1. Automatización en CI/CD y Tuberías Unix
- El motor opera nativamente sin terminal mediante descriptores no TTY o el flag `--headless`.
- La información de progreso se envía a `stderr`. `moofetch scan` escribe en `stdout` un enlace por línea.
- Los códigos de salida (`sysexits`) permiten control de flujo condicional en pipelines de bash/GitHub Actions.

### 4.2. Extensión de Navegador (WebExtensions)
- Se habilitará mediante un ejecutable daemon o *Native Messaging Host* (`cmd/moofetch-daemon`).
- El servicio recibe URLs y credenciales capturadas por el *service worker* vía JSON por `stdin` o WebSocket local.
- El daemon delega al `kernel.Dispatch` y reenvía los eventos de progreso en tiempo real al frontend de la extensión.

### 4.3. Interfaz Gráfica de Escritorio (Wails)
- La opción recomendada para el ecosistema Go es **Wails** (frente a Tauri), ya que compila el backend Go y el frontend web (React/Svelte) dentro de un único proceso binario nativo.
- Un controlador `App` en `cmd/moofetch-gui` instancia el `Kernel` y utiliza `runtime.EventsEmit` de Wails para proyectar el flujo de eventos hacia los componentes de UI web, sin requerir adaptadores FFI ni procesos secundarios.

---

## 5. Extensibilidad: cómo añadir un módulo

El diseño de microkernel estático permite añadir soporte para otra plataforma sin tocar el kernel ni la UI:

1. Crear un paquete en `internal/plugins/<nombre>` que implemente `kernel.DownloaderPlugin` (definida en `internal/kernel/kernel.go`, consumer-driven): `Name() string`, `CanHandle(rawURL string) bool` y `Download(ctx, domain.Task, domain.ProgressFunc) (*domain.Result, error)`.
2. El plugin importa solo `internal/domain` y `internal/logger`; **nunca** `kernel` ni `tui`. Si la autenticación falla de forma irrecuperable, devuelve un error que cumpla `domain.FatalAuthError` para activar el circuit breaker.
3. Cablearlo en el Composition Root (`cmd/moofetch/main.go`, función `initKernel`) pasándolo en `kernel.WithPlugins([]kernel.DownloaderPlugin{...})`. El `Registry` lo elige por `CanHandle(url)`; no hay `init()` ni registro global.
4. Añadir tests con servidor HTTP falso (como los de `plugins/moodle`) y registrar el cambio en [traceability.md](traceability.md).

**Base para futuros clientes:** `kernel` y `domain` no dependen de UI, stdout ni HTTP concreto; solo exponen `Dispatch` y un flujo de eventos (`domain.EventHandler`). Por eso una **extensión de navegador** (vía un daemon que reciba JSON por `stdin` o WebSocket) y una **GUI de escritorio** pueden reutilizar el mismo núcleo sin modificarlo (ver 4.2 y 4.3). Ambas están *por implementar* (TR-016, TR-017).

---

## 6. Decisiones Arquitectónicas Registradas

Para profundizar en las decisiones técnicas y su justificación histórica, consultar los Architectural Decision Records (ADRs):
- [ADR 001: Interfaz Headless, Tuberías Unix y Códigos de Salida POSIX](adr/001-interfaz-headless-posix.md)
- [ADR 002: Desacoplamiento de Dominio, Microkernel Estático y Patrón Consumer-Driven para Plugins](adr/002-arquitectura-modular-y-dominio.md)
- [ADR 003: Detección Automática del Token de Sesión Moodle](adr/003-deteccion-automatica-de-token.md)
- [ADR 004: Rebranding a MooFetch](adr/004-rebranding-moofetch.md)
- [ADR 005: Listar recursos de una página del campus (`scan`)](adr/005-scan-de-recursos.md)
- [ADR 006: Autenticación y navegación por la API móvil de Moodle](adr/006-autenticacion-api-movil.md)

El estado de cada funcionalidad y lo pendiente están en [traceability.md](traceability.md).
