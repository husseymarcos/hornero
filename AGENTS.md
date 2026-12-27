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

## Estructura

- `bootstrap/app.go` — opciones de la app, rutas, middleware, driver SQLite, migraciones, seeders, comandos, schedule, listeners, jobs y servicios.
- `routes/` — rutas web, API y canales.
- `handlers/` — handlers organizados por recurso.
- `models/` — modelos de la base y `CurrentUser`.
- `services/` — servicios de la app, armados en `services.New` y leídos con `services.From(ctx)`.
- `commands/`, `jobs/`, `events/`, `listeners/` — comandos, trabajos y eventos.
- `database/` — migraciones, seeders y factories.
- `resources/js/pages/` — páginas Inertia en React; `resources/js/tests/` — tests de frontend.
- `resources/views/app.html` — plantilla raíz HTML.
- `tests/feature/` — tests de features en Go; `tests/e2e/` — pruebas Playwright.
- `lang/` — traducciones (cuando haga falta).

## Comandos

Preparar el entorno local (una vez por clon):

```sh
cp .env.example .env
chmod 600 .env
go run . key:generate
npm ci
```

Verificación completa (lo mismo que corre CI en `.github/workflows/ci.yml`):

```sh
gofmt -l .
go vet ./...
go test ./...
npm run types:check
npm run check
npm test
npm run build
go run . migrate --force
npm run test:e2e
```

- Arreglar formato Go: `gofmt -w .`
- Arreglar lint/formato del frontend: `npm run check:fix`
- Un solo paquete o test Go: `go test ./tests/feature -run Nombre`
- Instalar Chromium para Playwright (una vez): `npx playwright install chromium`
- Correr la app: `laravel dev` (CLI instalada) o `go run .` después de `npm run build`
- Comandos de consola: `laravel <comando>` o `go run . <comando>` (por ejemplo `go run . route:list`, `go run . migrate`)
- Documentación instalada: `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`

## Convenciones

- Mirá primero los docs del framework instalado (`go list -m -f '{{.Dir}}/docs' go.laravel.com`); no adivines APIs de Laravel PHP ni de otros frameworks de Go.
- Revisá archivos hermanos antes de agregar código y seguí los patrones existentes. Mantené los handlers flacos y orientados a recursos (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`); si no encaja, hacé un subrecurso enfocado.
- Go idiomático, claro y directo. Nombres del dominio, funciones chicas y estructura plana; sin capas especulativas. Comentarios solo para explicar un *por qué* no obvio.
- Tests de features HTTP con `tests.New(t)` y fakes de subsistemas; testeá comportamiento de la app, no el framework. En tests de DB usá `laraveltest.RefreshDatabase` (ya activo en `tests/tests.go`).
- Frontend con Inertia v3, React, TypeScript y Tailwind v4 (`@theme` en `resources/css/app.css`, sin `tailwind.config.js`). Props tipadas y `<Link>` de Inertia para navegación interna.
- Playwright apunta a `http://localhost:8000` (el mismo origen que `APP_URL`, necesario para passkeys) y levanta la app con `go run .`; necesita `.env`, base migrada y `npm run build` hechos.
- Cargá la skill correspondiente de `.agents/skills/` cuando toques áreas específicas (modelos, validación, auth, colas, testing, Inertia).
