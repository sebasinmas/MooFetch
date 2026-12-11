# Estado de las funcionalidades de MooFetch

Qué falta y qué está hecho. La fuente de verdad es [`traceability.json`](traceability.json): ahí están la descripción, la rama, el commit y la evidencia de cada item. Las tablas se generan; no las edites a mano.

- `implementado`: está en `develop`, con código y tests. La verificación manual pendiente tiene su propio item.
- `en proceso`: hay trabajo en una rama sin fusionar.
- `por implementar`: aún no está hecho. Su fecha es `null`.

La fecha es la del commit principal. La versión es el tag más antiguo que contiene ese commit; `—` si aún no se publica.

<!-- BEGIN TABLE -->

## Pendiente

| ID | Funcionalidad | Estado |
| :--- | :--- | :--- |
| TR-007 | Verificación manual de autodetección en Chrome | por implementar |
| TR-008 | Verificación manual de autodetección en Edge | por implementar |
| TR-009 | Verificación manual de autodetección en Opera | por implementar |
| TR-010 | Verificación manual de autodetección en Safari (solo macOS) | por implementar |
| TR-016 | Extensión de navegador | por implementar |
| TR-017 | Aplicación de escritorio (GUI) | por implementar |
| TR-019 | Verificación manual de autodetección en Firefox (session store) | por implementar |
| TR-035 | Verificación manual en Windows con varios navegadores | por implementar |
| TR-044 | Verificación manual de autodetección en Brave | por implementar |
| TR-045 | Carpetas anidadas en la ruta con cookie | por implementar |
| TR-046 | Soporte para Canvas LMS y Blackboard Learn | por implementar |
| TR-047 | Instalación con gestores de paquetes (brew, scoop, winget y AUR) | por implementar |
| TR-048 | Actualizar textos desactualizados del programa | por implementar |
| TR-049 | Errores de descarga ilegibles en modo cookie | por implementar |
| TR-050 | Sesión expirada con descargas en paralelo termina con código 130 | por implementar |
| TR-051 | Un curso que no se puede leer se omite y el programa termina con código 0 | por implementar |
| TR-052 | Compilar las releases con una versión de Go con soporte | por implementar |
| TR-053 | Interrumpir la descarga puede terminar con código 0 | por implementar |
| TR-054 | Acceso denegado por la API deja un bucle de inicio de sesión | por implementar |
| TR-055 | Decodificar entidades HTML en nombres de curso, sección y carpeta | por implementar |
| TR-056 | Campus en un subdirectorio o con puerto propio | por implementar |
| TR-057 | go install instala una versión antigua | por implementar |
| TR-058 | Exigir tests y rama correcta antes de publicar una release | por implementar |
| TR-059 | Reducir permisos y fijar versiones en los workflows | por implementar |
| TR-060 | Comandos de test de Windows que fallan en PowerShell | por implementar |
| TR-061 | Ejecutar los tests en Windows | por implementar |
| TR-062 | Pendientes de prioridad baja | por implementar |
| TR-063 | Huecos de tests que quedan | por implementar |
| TR-064 | Salir al empezar la descarga puede dejar la interfaz colgada | por implementar |

## Hecho

| ID | Funcionalidad | Fecha | Versión |
| :--- | :--- | :---: | :---: |
| TR-001 | Stack base: Go + Cobra + Charm + Bubble Tea | 2026-09-03 | v1.0.0 |
| TR-002 | Microkernel estático con inyección de dependencias | 2026-09-04 | v1.1.0 |
| TR-003 | Logo / splash con vaca (marca MooFetch) | 2026-09-03 | v1.1.0 |
| TR-004 | Selección de campus (UFRO: campusvirtual.ufro.cl) | 2026-09-29 | v1.1.0 |
| TR-005 | Extracción automática de MoodleSession (Chrome/Chromium/Edge/Opera/Brave vía kooky) | 2026-09-29 | v1.1.0 |
| TR-006 | Firefox: cookie de sesión desde sessionstore-backups | 2026-09-29 | v2.0.0 |
| TR-011 | Pegado de enlaces Moodle: TUI, CleanURLs, -f/-u y stdin | 2026-09-04 | v1.1.0 |
| TR-012 | Modo headless y códigos de salida POSIX | 2026-09-04 | v1.1.0 |
| TR-013 | Cobertura de tests superior al 80% por paquete | 2026-09-29 | v1.1.0 |
| TR-014 | CI de PR y release con GoReleaser | 2026-09-03 | v1.0.0 |
| TR-015 | golangci-lint en CI | 2026-10-24 | v2.0.0 |
| TR-018 | Orden del flujo interactivo: logo, campus y consentimiento en pantallas separadas | 2026-10-24 | v2.0.0 |
| TR-020 | Tests de integración de cookie y descargas rotas; endurecimiento de descargas | 2026-10-19 | v2.0.0 |
| TR-021 | Comando scan: listar recursos de una página del campus | 2026-10-24 | v2.0.0 |
| TR-022 | Verificación manual de scan contra el campus real | 2026-10-24 | v2.0.0 |
| TR-023 | Ayuda de la CLI legible: flags agrupadas, códigos de salida y pipeline compartido | 2026-10-24 | v2.0.0 |
| TR-024 | Patchnotes legibles en GitHub: changelog agrupado y validación de títulos de PR | 2026-10-24 | v2.0.0 |
| TR-025 | Asistente interactivo: elegir recursos escaneados en vez de pegar enlaces | 2026-10-24 | v2.0.0 |
| TR-026 | Modo --demo guiado y cinta VHS para el video del README | 2026-10-25 | v3.0.0 |
| TR-027 | README orientado a nuevos usuarios, con demo arriba y badges de estado | 2026-10-25 | v3.0.0 |
| TR-028 | Configuración local de asistentes de IA fuera del repositorio (.claude/ y CLAUDE.md) | 2026-10-25 | v3.0.0 |
| TR-029 | Diagnóstico por navegador y comando moofetch doctor | 2026-10-25 | v3.0.0 |
| TR-030 | Firefox robusto en Windows: archivos en uso, reintentos y copiar-leer-eliminar | 2026-10-25 | v3.0.0 |
| TR-031 | Chrome y Edge en Windows: cookies cifradas (v20), mensaje claro y decisión de ruta | 2026-10-25 | v3.0.0 |
| TR-032 | Releases solo amd64 y Mac universal, con archivos MooFetch-Windows, MooFetch-Linux y MooFetch-Mac | 2026-10-25 | v3.0.0 |
| TR-033 | Verificación en Windows sin CI: script de compilación cruzada y guía previa a cada tag | 2026-10-25 | v3.0.0 |
| TR-034 | Nombres de archivo seguros en Windows | 2026-10-25 | v3.0.0 |
| TR-036 | Spike de la API móvil de Moodle (compuerta humana) | 2026-10-25 | v3.0.0 |
| TR-037 | Autenticación por API móvil: usuario y contraseña a token en memoria | 2026-10-25 | v3.0.0 |
| TR-038 | Navegar cursos, secciones y archivos vía API móvil | 2026-10-25 | v3.0.0 |
| TR-039 | Redacción de tokens, contraseñas y cookies en logs y errores | 2026-10-25 | v3.0.0 |
| TR-040 | Pantallas sin restos en Windows (consolas clásicas) | 2026-10-26 | — |
| TR-041 | Carpetas anidadas y rutas largas en Windows | 2026-10-26 | — |
| TR-042 | Nombre del curso y atajos resaltados | 2026-10-26 | — |
| TR-043 | Errores visibles en Windows, sin archivos pisados y una sola carpeta por sección | 2026-12-11 | — |

<!-- END TABLE -->

## Cómo mantenerlo

Todo cambio que se fusione añade o actualiza su item `TR-` en el JSON.

```bash
go run scripts/gen-traceability.go                 # regenera las tablas
go run scripts/gen-traceability.go -check          # falla si están desactualizadas (también en CI)
go run scripts/gen-traceability.go -notes v3.0.0   # items de una versión
```

Las notas de cada release salen de los commits, no de este documento (ver [workflow.md](workflow.md)).
