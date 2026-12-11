# Trazabilidad de funcionalidades de MooFetch

Este documento responde a la pregunta «¿qué tiene el proyecto, desde cuándo y en qué estado está?». Sirve como base para generar notas de versión (*patchnotes*).

> **Fuente de verdad:** [`traceability.json`](traceability.json). La tabla de abajo **se genera** desde ese JSON con `go run scripts/gen-traceability.go`; no la edites a mano (los cambios se pierden). Edita el JSON y vuelve a generar.

## Vocabulario fijo de estados

| Estado | Significado |
| :--- | :--- |
| `implementado` | Está en la rama `develop` (código y tests). Si la verificación manual está pendiente, se indica en la descripción del item y tiene su propio item. |
| `en proceso` | Existe trabajo en una rama que **aún no se fusiona** (hoy: ninguno). Las únicas ramas permanentes son `develop` y `main`. |
| `por implementar` | No existe código aún; la fecha del item es `null`. |

La **fecha** es la del commit principal (`git log`). La **versión** es el tag más antiguo que contiene ese commit (`v1.0.0`, `v1.1.0`); `null` si aún no se publica.

## Tabla

<!-- BEGIN TABLE -->
| ID | Funcionalidad | Fecha | Estado | Rama/commit | Versión |
| :--- | :--- | :---: | :---: | :--- | :---: |
| TR-001 | Stack base: Go + Cobra + Charm + Bubble Tea | 2026-09-03 | implementado | `develop` / `563c378` | v1.0.0 |
| TR-002 | Microkernel estático con inyección de dependencias | 2026-09-04 | implementado | `develop` / `45c4083` | v1.1.0 |
| TR-003 | Logo / splash con vaca (marca MooFetch) | 2026-09-03 | implementado | `develop` / `e2c6510` | v1.1.0 |
| TR-004 | Selección de campus (UFRO: campusvirtual.ufro.cl) | 2026-09-29 | implementado | `develop` / `68ef9f3` | v1.1.0 |
| TR-005 | Extracción automática de MoodleSession (Chrome/Chromium/Edge/Opera/Brave vía kooky) | 2026-09-29 | implementado | `develop` / `68ef9f3` | v1.1.0 |
| TR-006 | Firefox: cookie de sesión desde sessionstore-backups | 2026-09-29 | implementado | `develop` / `7c20081` | v2.0.0 |
| TR-007 | Verificación manual de autodetección en Chrome | — | por implementar | — | — |
| TR-008 | Verificación manual de autodetección en Edge | — | por implementar | — | — |
| TR-009 | Verificación manual de autodetección en Opera | — | por implementar | — | — |
| TR-010 | Verificación manual de autodetección en Safari (solo macOS) | — | por implementar | — | — |
| TR-011 | Pegado de enlaces Moodle: TUI, CleanURLs, -f/-u y stdin | 2026-09-04 | implementado | `develop` / `6605513` | v1.1.0 |
| TR-012 | Modo headless y códigos de salida POSIX | 2026-09-04 | implementado | `develop` / `0120fa8` | v1.1.0 |
| TR-013 | Cobertura de tests superior al 80% por paquete | 2026-09-29 | implementado | `develop` / `0bd7ed9` | v1.1.0 |
| TR-014 | CI de PR y release con GoReleaser | 2026-09-03 | implementado | `develop` / `fbfe103` | v1.0.0 |
| TR-015 | golangci-lint en CI | 2026-10-24 | implementado | `develop` / `e821d2f` | v2.0.0 |
| TR-016 | Extensión de navegador | — | por implementar | — | — |
| TR-017 | Aplicación de escritorio (GUI) | — | por implementar | — | — |
| TR-018 | Orden del flujo interactivo: logo, campus y consentimiento en pantallas separadas | 2026-10-24 | implementado | `develop` / `52df60b` | v2.0.0 |
| TR-019 | Verificación manual de autodetección en Firefox (session store) | — | por implementar | — | — |
| TR-020 | Tests de integración de cookie y descargas rotas; endurecimiento de descargas | 2026-10-19 | implementado | `develop` / `1b006e8` | v2.0.0 |
| TR-021 | Comando scan: listar recursos de una página del campus | 2026-10-24 | implementado | `develop` / `480c4a1` | v2.0.0 |
| TR-022 | Verificación manual de scan contra el campus real | 2026-10-24 | implementado | `develop` | v2.0.0 |
| TR-023 | Ayuda de la CLI legible: flags agrupadas, códigos de salida y pipeline compartido | 2026-10-24 | implementado | `develop` / `75410f2` | v2.0.0 |
| TR-024 | Patchnotes legibles en GitHub: changelog agrupado y validación de títulos de PR | 2026-10-24 | implementado | `develop` / `e821d2f` | v2.0.0 |
| TR-025 | Asistente interactivo: elegir recursos escaneados en vez de pegar enlaces | 2026-10-24 | implementado | `develop` / `51e556f` | v2.0.0 |
| TR-026 | Modo --demo guiado y cinta VHS para el video del README | 2026-10-25 | implementado | `develop` / `57549aa` | v3.0.0 |
| TR-027 | README orientado a nuevos usuarios, con demo arriba y badges de estado | 2026-10-25 | implementado | `develop` / `bc7b0b3` | v3.0.0 |
| TR-028 | Configuración local de asistentes de IA fuera del repositorio (.claude/ y CLAUDE.md) | 2026-10-25 | implementado | `develop` / `56627c8` | v3.0.0 |
| TR-029 | Diagnóstico por navegador y comando moofetch doctor | 2026-10-25 | implementado | `develop` / `bbb2a8b` | v3.0.0 |
| TR-030 | Firefox robusto en Windows: archivos en uso, reintentos y copiar-leer-eliminar | 2026-10-25 | implementado | `develop` / `bbb2a8b` | v3.0.0 |
| TR-031 | Chrome y Edge en Windows: cookies cifradas (v20), mensaje claro y decisión de ruta | 2026-10-25 | implementado | `develop` / `bbb2a8b` | v3.0.0 |
| TR-032 | Releases solo amd64 y Mac universal, con archivos MooFetch-Windows, MooFetch-Linux y MooFetch-Mac | 2026-10-25 | implementado | `develop` / `5fe47b3` | v3.0.0 |
| TR-033 | Verificación en Windows sin CI: script de compilación cruzada y guía previa a cada tag | 2026-10-25 | implementado | `develop` / `2967581` | v3.0.0 |
| TR-034 | Nombres de archivo seguros en Windows | 2026-10-25 | implementado | `develop` / `6133d21` | v3.0.0 |
| TR-035 | Verificación manual en Windows con varios navegadores | — | por implementar | — | — |
| TR-036 | Spike de la API móvil de Moodle (compuerta humana) | 2026-10-25 | implementado | `develop` | v3.0.0 |
| TR-037 | Autenticación por API móvil: usuario y contraseña a token en memoria | 2026-10-25 | implementado | `develop` / `82dce39` | v3.0.0 |
| TR-038 | Navegar cursos, secciones y archivos vía API móvil | 2026-10-25 | implementado | `develop` / `82dce39` | v3.0.0 |
| TR-039 | Redacción de tokens, contraseñas y cookies en logs y errores | 2026-10-25 | implementado | `develop` / `5033295` | v3.0.0 |
| TR-040 | Pantallas sin restos en Windows (consolas clásicas) | 2026-10-26 | implementado | `develop` / `7bbbc83` | — |
| TR-041 | Carpetas anidadas y rutas largas en Windows | 2026-10-26 | implementado | `develop` / `7bbbc83` | — |
| TR-042 | Nombre del curso y atajos resaltados | 2026-10-26 | implementado | `develop` / `7bbbc83` | — |
| TR-043 | Errores visibles en Windows, sin archivos pisados y una sola carpeta por sección | 2026-12-11 | implementado | `develop` | — |
<!-- END TABLE -->

## Notas

- **Orden del flujo interactivo (TR-018):** el splash con el logo se muestra primero y luego cada decisión (campus, consentimiento) tiene su pantalla. Se publicó en v2.0.0 y el dueño lo verificó en uso real el 2026-10-24; detalle en [TASK-09](tasks/TASK-09-orden-logo-campus.md).
- **Firefox (TR-006):** el arreglo se originó en la rama `fix/cookie-autodetect` (commit `7c20081`) y está fusionado en `develop`; la verificación manual es TR-019. Detalle en [ADR 003](adr/003-deteccion-automatica-de-token.md).
- **Verificación manual (TR-007 a TR-010):** ningún navegador se ha verificado manualmente contra el campus real; los tests usan un proveedor de cookies falso. Ver [TASK-08](tasks/TASK-08-verificacion-manual-navegadores.md).
- **`scan` (TR-021, TR-022):** el dueño lo verificó contra el campus real el 2026-10-24, así que se queda ([ADR 005](adr/005-scan-de-recursos.md)).
- **Windows (TR-035, TR-040 a TR-043):** TR-040 a TR-043 aún no tienen versión publicada. Antes del próximo tag falta la verificación manual en Windows (TR-035).

## Cómo mantenerlo

Regla: **todo cambio que se fusione debe añadir o actualizar su item `TR-` en `traceability.json`** (estado, rama, commit, versión, evidencia) y regenerar la tabla.

```bash
# Regenerar la tabla de este documento
go run scripts/gen-traceability.go

# Verificar que está al día (útil antes de abrir la PR)
go run scripts/gen-traceability.go -check
```

## Cómo generar patchnotes

Las notas de una versión salen de los items cuyo campo `version` coincide con el tag:

```bash
# Con el script (Markdown listo para pegar en la Release)
go run scripts/gen-traceability.go -notes v1.1.0

# Alternativa con jq
jq -r '.[] | select(.version == "v1.1.0") | "- \(.id) \(.titulo) (\(.estado))"' docs/traceability.json
```

Al preparar una versión nueva: pasar los items fusionados de `en proceso` a `implementado`, asignarles `version` y `fecha`, y generar las notas con el comando anterior. Los commits convencionales (`feat:`, `fix:`) siguen alimentando el changelog automático de GoReleaser (ver [workflow.md](workflow.md)).
