<p align="center">
  <img src="brand/hornero.svg" alt="Hornero: silueta negra de un hornero sobre fondo amarillo" width="160" />
</p>

<h1 align="center">Hornero</h1>

<p align="center">
  <strong>Calendario personal de pagos fijos, con el precio final en pesos.</strong><br/>
  Laravel for Go · Inertia.js + React + TypeScript + Tailwind · SQLite · PWA
</p>

---

> **En desarrollo.** La base ya arranca con Laravel for Go, SQLite, frontend Inertia y CI. La especificación y las tareas pendientes están en los [issues](https://github.com/husseymarcos/hornero/issues).

## ¿Por qué Hornero?

En Argentina, una suscripción de USD 10 no sale USD 10. Se le suman IVA, Ingresos Brutos y, si la pagás en pesos, una percepción a cuenta de Ganancias. El total cambia con el dólar y con la forma de pago. Los calendarios de suscripciones no lo calculan, y las calculadoras de impuestos no te avisan cuándo vence.

**Hornero** junta las dos cosas, para una sola persona y en su propio servidor:

- **Qué viene y cuánto falta**: el próximo pago, el calendario del mes y el total pendiente en pesos.
- **Precio final**: impuestos desglosados, con porcentajes editables y la cotización del día.
- **Cómo conviene pagar**: compara pagar en pesos, con tus dólares o con tarjeta global.
- **Todos los pagos fijos**: suscripciones, alquiler, servicios y expensas, en pesos o dólares.
- **Nada se da por pagado solo**: si pasó la fecha y no lo confirmaste, queda "por confirmar".
- **Avisos en el teléfono**: antes de cada vencimiento y del fin de una prueba gratis.

El hornero construye su casa de barro. Este cuida los gastos de la tuya.

## Stack

| Capa | Tecnología | Rol |
|---|---|---|
| **Backend + BD** | [Laravel for Go](https://laravel.com/go) (SQLite) | Un único binario: páginas, tareas programadas, avisos y datos |
| **Frontend** | Inertia.js (React/TS) + Tailwind CSS | App web instalable, pensada primero para iPhone |
| **Calendario** | [Payment calendar](https://curveui.com/components/payment-calendar) de Curve UI, adaptado | Mes con hojas que se despegan |
| **Núcleo** | Go puro | Impuestos y vencimientos, en centavos enteros |
| **Cotizaciones** | [DolarApi](https://dolarapi.com) | Dólar oficial, MEP y cripto |

## Aviso

Los montos son estimaciones y no son asesoramiento impositivo. Las alícuotas cambian: compará con tu resumen y corregilas en Ajustes.

## Probarla en local

Requisitos: Go 1.27 o posterior, Node.js 22 y Git. La CLI de Laravel (`laravel`) es opcional; sin ella se usa `go run .`.

```sh
cp .env.example .env
chmod 600 .env
go run . key:generate
npm ci
npm run build
go run . migrate
go run .
```

Abrí <http://localhost:8000>; `GET /up` responde 200. La base SQLite queda en `storage/database.sqlite`.

Para crear tu acceso, corré `go run . owner:invite` y abrí el enlace que imprime en el mismo origen (`localhost:8000`). El enlace sirve una sola vez y vence en 15 minutos.

- Para entrar hace falta una passkey (Face ID, Touch ID o llave de seguridad).
- Si perdés tus passkeys, guardá el código de recuperación que se muestra una sola vez al registrar la primera.

- Para reiniciar la base: borrá `storage/database.sqlite*` y corré `go run . migrate`.
- Con la CLI instalada, `laravel dev` levanta la app, el worker y Vite con recarga en caliente.
- Verificación: `go test ./...`, `go vet ./...`, `npm run types:check`, `npm run check`, `npm test`, `npm run build` y `npm run test:e2e` (requiere `npx playwright install chromium` una vez). Los comandos exactos están en [`AGENTS.md`](AGENTS.md).

## Documentación

- [`AGENTS.md`](AGENTS.md): reglas para trabajar en el código.
- [`docs/COPIAS.md`](docs/COPIAS.md): cómo exportar y restaurar tus datos, y cómo hacer copias de la base.
- [`docs/AVISOS.md`](docs/AVISOS.md): claves VAPID, activación en el teléfono, horarios, entregas y prueba de avisos.
- [`docs/DEPLOY.md`](docs/DEPLOY.md): secretos, DNS, primer deploy, `owner:invite`, copias y rollback.
- [Issues](https://github.com/husseymarcos/hornero/issues): especificación completa y tareas, en orden.

## Licencia

[MIT](LICENSE.md)
