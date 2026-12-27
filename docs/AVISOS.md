# Avisos en el teléfono

Hornero manda un solo aviso por día a cada dispositivo cuando hay cobros que vencen hoy o dentro de los días de anticipación configurados, y cuando termina una prueba gratis dentro de esa anticipación.

## Configurar las claves VAPID

Las claves viven solo en `.env` del servidor. La pública se comparte con el navegador para suscribirlo; la privada nunca se envía al navegador ni se escribe en los logs.

```sh
go run . push:keys
```

El comando genera el par VAPID y lo guarda en `.env`. Si ya había claves, no las pisa salvo que pases `--force`. Para imprimir un par sin tocar `.env` (por ejemplo, para copiarlo a mano a un gestor de secretos) usá `go run . push:keys --show`.

## Activar en el teléfono

En **Ajustes → Avisos**, tocá **Activar avisos**. Recién en ese momento el navegador pide permiso. Se pueden registrar varios dispositivos y quitar cada uno desde la lista. **Enviar prueba** manda un aviso de prueba a los dispositivos registrados.

En iPhone hacen falta iOS 16.4 o posterior y la app instalada en la pantalla de inicio. Si no se cumple, Ajustes muestra los pasos: Compartir → “Agregar a inicio”.

## Cuándo se envían

- Hora por defecto: 09:00 de `America/Argentina/Buenos_Aires`. Se cambia en Ajustes junto con los días de anticipación (0 a 14; por defecto 3).
- Cada pago puede usar lo general, otra anticipación o no avisar.
- No se avisa de cobros pagados, omitidos, pausados ni de pagos terminados.
- Todo lo del día va en un solo aviso. Hasta tres ítems se detallan (`Hoy: Alquiler $600.000,00. En 3 días: Internet $25.000,00.`); si hay más, se resume. Al tocarlo abre el pago si es uno solo, o Inicio si son varios.
- Si el servidor estaba caído a la hora elegida, el programador lo envía ese mismo día al volver, hasta las 21:00. Pasada esa hora no se manda; al día siguiente corre el aviso nuevo.
- El programador del framework trabaja en UTC; la ventana se calcula con el reloj de Buenos Aires.

## Entrega y reintentos

- Un registro único por suscripción y día de Buenos Aires evita duplicados si la tarea corre dos veces o el proceso se reinicia.
- Las respuestas 404 o 410 eliminan la suscripción vencida. Los errores temporales (red, 5xx, 408, 429) se reintentan con espera, hasta 3 intentos en total, siempre con el mismo aviso.
- El service worker siempre llama a `showNotification` ante cualquier evento `push`, incluso si el payload está vacío o no se puede leer, como exige iOS.

## Endpoints y prueba

Las rutas requieren sesión iniciada:

| Método y ruta | Uso |
|---|---|
| `POST /ajustes/avisos` | Registra o actualiza la suscripción del navegador (`endpoint`, `keys.p256dh`, `keys.auth`, `name` opcional). |
| `DELETE /ajustes/avisos/{id}` | Quita un dispositivo. |
| `POST /ajustes/avisos/prueba` | Envía el aviso de prueba a los dispositivos registrados. Es el endpoint de prueba de Hornero. |
| `PUT /ajustes/avisos` | Guarda `dias` (0 a 14) y `hora` (`HH:MM`, hasta las 21:00). |

El `PushSubscription.endpoint` que arma el navegador es la URL del servicio push del navegador (por ejemplo, el de Apple o Google), no un endpoint de prueba de la app. El framework no expone otro endpoint de prueba para push: para verificar la entrega se usa el botón **Enviar prueba** o `POST /ajustes/avisos/prueba`. En los tests de Go nunca se envían avisos reales: el entorno de pruebas vacía las claves VAPID y los tests reemplazan el emisor por un fake.

## Copia de datos

La exportación JSON incluye los ajustes de avisos y la preferencia de cada pago, pero no incluye dispositivos suscriptos ni claves VAPID.
