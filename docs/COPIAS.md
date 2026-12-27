# Copias de tus datos

## Exportar y restaurar

En **Ajustes → Tus datos**, **Descargar mis datos** genera un archivo `hornero-datos.json` con:

- la versión del formato y la fecha de exportación;
- los ajustes de impuestos y de avisos;
- los medios de pago;
- los pagos, con su preferencia de avisos;
- los cobros, con su precio, cotizaciones, porcentajes y desglose congelados al confirmarlos;
- las cotizaciones guardadas.

Todos los importes son enteros en centavos (ARS) o cents (USD). La copia no incluye passkeys, códigos de recuperación, sesiones, invitaciones, dispositivos ni claves.

La descarga se arma en memoria, lleva `Cache-Control: no-store` y no se guarda en el servidor.

Para restaurarla en otra instalación, con la base SQLite ya migrada y **sin pagos ni medios de pago cargados**, corré:

```sh
go run . data:import hornero-datos.json
```

El comando valida todo el archivo antes de escribir y carga los datos en una sola transacción. Si ya hay pagos o medios de pago, se niega sin tocar nada. No crea ni modifica la persona ni su acceso. Una versión de formato desconocida da un error claro.

## Copia automática de la base

La copia de seguridad automática de la app es el archivo SQLite completo (`storage/database.sqlite`). El JSON de Ajustes sirve para llevarte tus datos y restaurarlos, no reemplaza esa copia.

Con la app en uso, copiar solo el archivo `.sqlite` puede perder cambios recientes. Usá una herramienta que haga copias consistentes, como [Revive](https://github.com/husseymarcos/revive).
