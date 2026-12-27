#!/bin/sh
set -eu

# El volumen de storage puede arrancar vacío en el primer deploy.
mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs

# Solo el rol web (el binario sin argumentos, o con `serve`) migra antes de
# atender pedidos. Worker y schedule corren subcomandos y no migran, así no
# compiten por el lock de SQLite. Si la migración falla, el contenedor sale y
# Kamal sigue sirviendo la versión anterior.
case "$*" in
    "./app" | "/app/app" | "./app serve" | "/app/app serve")
        ./app migrate --force
        ;;
esac

exec "$@"
