<p align="center">
  <img src="brand/hornero.svg" alt="Hornero: silueta negra de un hornero sobre fondo amarillo" width="160" />
</p>

<h1 align="center">Hornero</h1>

<p align="center">
  <strong>Calendario personal de pagos fijos, con el precio final en pesos.</strong><br/>
  Laravel for Go · Inertia.js + React + TypeScript + Tailwind · SQLite · PWA
</p>

---

> **En construcción.** Todavía no hay código para instalar. La especificación y las tareas están en los [issues](https://github.com/husseymarcos/hornero/issues).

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

## Documentación

- [`AGENTS.md`](AGENTS.md): reglas para trabajar en el código.
- [Issues](https://github.com/husseymarcos/hornero/issues): especificación completa y tareas, en orden.

## Licencia

[MIT](LICENSE.md)
