# Hornero

Calendario personal de pagos fijos con impuestos argentinos. Laravel for Go (`go.laravel.com`) + Inertia React/TS/Tailwind, SQLite.

- La especificación es el issue #1. Cada tarea es un sub-issue: leé los dos antes de empezar, y solo tomá uno cuyos bloqueos estén cerrados.
- Documentación del framework instalado: `go list -m -f '{{.Dir}}/docs' go.laravel.com`. Está en beta: seguí esos docs, no la memoria.

## Reglas

- **Plata:** enteros en centavos (ARS) o cents (USD). Nunca `float`. Los porcentajes son puntos básicos (21% = 2100).
- **Fechas:** los vencimientos son días (`2026-12-23`) en `America/Argentina/Buenos_Aires`, no instantes. En tests, el reloj se fija.
- **Pagado:** ningún pago pasa a pagado sin que la persona lo confirme.
- **Historial:** un cobro confirmado no se recalcula nunca.
- **Un solo usuario:** no agregues registro, equipos ni roles.
- **Repo público:** no subas pagos, montos, resúmenes ni dominios reales. Los datos de ejemplo son inventados.
- **Textos de la app:** español rioplatense, cortos. Importes con `es-AR`.
- **Migraciones:** poné la hora real de creación en el nombre y revisá que no choque con `main`.
