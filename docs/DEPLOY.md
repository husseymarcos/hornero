# Deploy

Hornero se publica con [Solarbeam](https://github.com/husseymarcos/solarbeam): GitHub Actions construye la imagen, la sube a GHCR y Kamal la instala en `bulbasaur` detrás de `kamal-proxy`. Esta configuración deja todo listo; el primer deploy se hace en el issue de publicación.

## Piezas

| Archivo | Qué hace |
|---|---|
| `Dockerfile` | Construye el frontend (Node) y el binario Go (`CGO_ENABLED=0`), y arma una imagen Debian slim sin root con `ca-certificates` y `tzdata` (`America/Argentina/Buenos_Aires`). |
| `docker-entrypoint.sh` | Crea los directorios de `storage/` y corre `migrate --force` solo en el rol `web`, antes de empezar a atender. |
| `config/deploy.yml` | Kamal con roles `web`, `worker` y `schedule` en `bulbasaur`, SSL, `forward_headers`, healthcheck `/up` y el volumen `hornero_storage:/app/storage`. |
| `.kamal/secrets` | Lee los cinco secretos del entorno; no guarda valores. |
| `.env.deploy.example` | Plantilla de los secretos para un deploy manual. |
| `.github/workflows/deploy.yml` | Workflow de deploy **solo manual** por ahora. |
| `.github/workflows/ci.yml` | Checks de siempre más el job `image`, que construye la imagen en CI. |

Los tres roles comparten el volumen y por lo tanto la misma base SQLite. El driver de Laravel for Go abre cada conexión con `journal_mode=WAL`, `busy_timeout(5000)` y `foreign_keys=1`, así que si un rol está escribiendo los demás esperan hasta 5 segundos en lugar de fallar. La app además confía en `X-Forwarded-*` solo desde las redes privadas de Docker (`bootstrap/app.go`), para que `forward_headers` sirva para el origen HTTPS y la IP real.

El dominio no está escrito en el repo: sale de `APP_HOST` (solo el host, sin `https://`, por ejemplo `hornero.example.com`). Kamal evalúa `config/deploy.yml` con las variables del entorno. Cuando corre Solarbeam, su acción de deploy exporta todos los repository secrets a variables de entorno y recién después llama a `kamal deploy`; por eso `APP_HOST` llega al ERB del `proxy.host` y del `APP_URL` y, si falta, el deploy corta antes de conectarse al servidor.

## Secretos

En GitHub (Settings → Secrets and variables → Actions) tienen que estar:

| Secret | Cómo se obtiene |
|---|---|
| `APP_HOST` | El dominio o subdominio elegido, sin esquema ni barra final. |
| `APP_KEY` | Uno propio de producción: `go run . key:generate --show`. No reutilizar el de desarrollo. |
| `VAPID_PUBLIC_KEY` | El par de producción: `go run . push:keys --show` (o las claves que ya use el servidor). |
| `VAPID_PRIVATE_KEY` | La privada del mismo par. Nunca se comparte ni se pega en issues. |

`KAMAL_REGISTRY_PASSWORD` no se carga como repository secret: Solarbeam usa el `GITHUB_TOKEN` de la corrida para entrar a GHCR. `.kamal/secrets` también lo lee del entorno porque Kamal lo necesita del mismo modo que el resto.

Si falta cualquiera de los cinco, el deploy falla antes de deployar con un mensaje que nombra las variables faltantes y no imprime valores. Solarbeam además comprueba los nombres definidos en `.kamal/secrets` contra los repository secrets. Para cargar o cambiar uno:

```sh
gh secret set APP_HOST -R husseymarcos/hornero
gh secret set APP_KEY -R husseymarcos/hornero
gh secret set VAPID_PUBLIC_KEY -R husseymarcos/hornero
gh secret set VAPID_PRIVATE_KEY -R husseymarcos/hornero
gh secret list -R husseymarcos/hornero
```

Para correr Kamal a mano desde un checkout (por ejemplo para `owner:invite`) copiá `.env.deploy.example` a `.env.deploy` en el checkout principal, completalo y exportalo:

```sh
set -a; . ./.env.deploy; set +a
```

`.env.deploy` está ignorado por git. `KAMAL_REGISTRY_PASSWORD` a mano es un token de GitHub con `write:packages`, por ejemplo `gh auth token`. Usá Kamal `2.12.0` (`kamal _2.12.0_ ...`), la misma versión que Solarbeam, porque el `kamal-proxy` compartido del servidor es v0.9.2.

## DNS

Antes del primer deploy, el dominio de `APP_HOST` tiene que resolver a la IP pública de `bulbasaur` (`178.105.175.165`) con un registro `A`. Si el dominio es un apex y también querés `www`, agregá el registro que corresponda y sumá ese host a `proxy.hosts` en `config/deploy.yml` (hoy se usa un solo `proxy.host`).

El certificado de Let's Encrypt lo pide `kamal-proxy` durante el primer deploy, así que el DNS tiene que haber propagado antes. Comprobalo con:

```sh
dig +short "$APP_HOST"
```

## Primer deploy

1. Cargá los cuatro repository secrets de la tabla.
2. Verificá que el DNS resuelva a `bulbasaur`.
3. En GitHub, abrí **Actions → Deploy → Run workflow**, rama `main`. El workflow corre los checks (incluida la construcción de la imagen) y después llama a Solarbeam, que construye y sube la imagen `ghcr.io/husseymarcos/hornero/app` y ejecuta `kamal deploy`.
4. Seguí el log. Al terminar, verificá:

   ```sh
   curl -fsS "https://$APP_HOST/up"
   kamal app containers
   kamal logs
   ```

5. Creá tu acceso e imprimí un enlace de invitación de un solo uso (con las variables de entorno exportadas):

   ```sh
   kamal app exec --reuse "./app owner:invite"
   ```

   Abrí el enlace en el mismo origen (`https://$APP_HOST/invitacion/...`), registrá la passkey y guardá el código de recuperación fuera del teléfono. El enlace vence en 15 minutos y sirve una sola vez; no lo pegues en issues ni lo dejes en logs. Correr `owner:invite` de nuevo anula el anterior y no borra passkeys.

Deploy manual, si hace falta:

```sh
set -a; . ./.env.deploy; set +a
kamal _2.12.0_ deploy
```

Si una corrida se corta a la mitad y deja el lock de Kamal tomado, confirmá que no haya otro deploy en curso y liberalo con `kamal lock release`.

## Copias

Todo el estado está en el volumen `hornero_storage`, montado en `/app/storage`: la base SQLite (`database.sqlite`, `database.sqlite-wal` y `database.sqlite-shm`), sesiones, caché y logs. En el servidor el volumen queda en `/var/lib/docker/volumes/hornero_storage/_data`.

Con la app en uso, copiar solo `database.sqlite` puede perder cambios recientes. Hacé copias consistentes con SQLite (`backup`) o con [Revive](https://github.com/husseymarcos/revive), como explica [`docs/COPIAS.md`](COPIAS.md). Por ejemplo, desde una máquina con acceso SSH a `bulbasaur`:

```sh
ssh bulbasaur python3 - <<'PY'
import os, sqlite3, time
src = sqlite3.connect("file:/var/lib/docker/volumes/hornero_storage/_data/database.sqlite?mode=ro", uri=True)
os.makedirs("/root/backups", exist_ok=True)
dst_path = f"/root/backups/hornero-{time.strftime('%Y%m%d-%H%M%S')}.sqlite"
dst = sqlite3.connect(dst_path)
src.backup(dst)
print(dst_path, dst.execute("pragma integrity_check").fetchone()[0])
PY
```

La copia automática del servidor tiene que incluir el volumen `hornero_storage` (se configura en el issue de publicación). El JSON de **Ajustes → Tus datos** sirve para llevar los datos a otra instalación, no reemplaza la copia de la base.

Para restaurar una copia de la base (con el entorno exportado): pará los contenedores (`kamal app stop`), reemplazá `/var/lib/docker/volumes/hornero_storage/_data/database.sqlite` por la copia, borrá los `-wal` y `-shm` viejos, dejá el archivo como dueño `1000:1000` y volvé a arrancar (`kamal app start` o un deploy). Para restaurar el JSON, con la base migrada y sin pagos ni medios cargados, copiá el archivo al volumen (por ejemplo `/app/storage/hornero-datos.json`) y corré `kamal app exec --reuse "./app data:import /app/storage/hornero-datos.json"`; después borrá el archivo del volumen.

## Volver a la versión anterior

Kamal conserva las imágenes y contenedores anteriores. Mirá las versiones con `kamal app containers` y volvé a una anterior con:

```sh
kamal rollback <VERSION>
```

El rollback cambia la imagen, no deshace migraciones: las migraciones son solo hacia adelante. Si una versión nueva ya migró la base de una forma incompatible, lo seguro es publicar un arreglo en vez de volver atrás. Tampoco cambies `APP_KEY` ni el volumen entre versiones.

Si el deploy nuevo falla antes de pasar el healthcheck, Kamal no corta el tráfico: el contenedor anterior sigue sirviendo. Se arregla el error y se vuelve a deployar.

## Pasar a deploy automático

Hoy `.github/workflows/deploy.yml` solo tiene `on: workflow_dispatch`, a propósito. El issue de publicación lo cambia para que cada merge a `main` deploye solo. El cambio es agregar el disparo `push`:

```yaml
on:
    push:
        branches: [main]
    workflow_dispatch:
```

Las condiciones de los jobs ya están preparadas: `checks` corre siempre antes de deployar (reusa `ci.yml`, incluida la construcción de la imagen) y `deploy` solo sigue si terminó bien y la rama es `main`. El `concurrency` no cancela corridas en curso, para no dejar el lock de Kamal tomado. Después de ese cambio, `solarbeam doctor` también puede verificar que el workflow corre en `main`. Si más adelante se quiere evitar correr los checks dos veces en `main` (CI y deploy), alcanza con sacar `push` de `ci.yml` y confiar en los checks del workflow de deploy.
