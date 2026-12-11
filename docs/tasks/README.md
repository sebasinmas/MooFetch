# Backlog MooFetch (rebranding + calidad + autodetección de token)

Arquitectura objetivo: [../architecture.md](../architecture.md). Decisiones: [ADR 003](../adr/003-deteccion-automatica-de-token.md), [ADR 004](../adr/004-rebranding-moofetch.md), [ADR 005](../adr/005-scan-de-recursos.md), [ADR 006](../adr/006-autenticacion-api-movil.md). Estado por funcionalidad: [traceability.md](../traceability.md).

```mermaid
graph TD
    T01[TASK-01 Rebrand] --> T02[TASK-02 Cobra help]
    T01 --> T04[TASK-04 Token autodetect]
    T02 --> T03[TASK-03 Tests edge cases]
    T04 --> T03
    T03 --> T05[TASK-05 Verificación final]
    T05 --> T06[TASK-06 Cobertura > 80%]
    T04 --> T07[TASK-07 Firefox session store]
    T04 --> T08[TASK-08 Verificación manual navegadores]
    T04 --> T09[TASK-09 Logo antes del campus]
    T07 --> T08
```

| Tarea | Estado |
| :--- | :---: |
| [TASK-01 Rebranding a MooFetch](TASK-01-rebrand-moofetch.md) | [x] |
| [TASK-02 Limpieza de ayuda Cobra](TASK-02-cobra-help-cleanup.md) | [x] |
| [TASK-03 Tests de casos borde y QoL](TASK-03-unit-tests-edge-cases.md) | [x] |
| [TASK-04 Autodetección de token](TASK-04-token-autodetect.md) | [x] |
| [TASK-05 Verificación final](TASK-05-final-verification.md) | [x] |
| [TASK-06 Cobertura > 80%](TASK-06-coverage-80.md) | [x] |
| [TASK-07 Firefox session store](TASK-07-firefox-session-store.md) (fusionada; verificación manual en Firefox pendiente) | [ ] |
| [TASK-08 Verificación manual Edge/Opera/Safari/Chrome](TASK-08-verificacion-manual-navegadores.md) | [ ] |
| [TASK-09 Logo antes de la selección de campus](TASK-09-orden-logo-campus.md) (hecho) | [x] |
| [TASK-10 Spike de la API móvil de Moodle](TASK-10-spike-api-movil.md) (hecho) | [x] |

Requisito de toolchain: Go 1.24+ (ver `go.mod`).

Reglas para agentes: no hacer commits salvo petición; TASK-02 y TASK-04 tocan `root.go`/`form.go`, por lo que se ejecutan en worktrees aislados; marcar el checkbox al terminar.
