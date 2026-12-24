#!/bin/sh
set -e

# Si no se define APP_KEY, se genera una vez y se guarda en el volumen compartido.
if [ -z "$APP_KEY" ]; then
    llave=storage/app/.app_key
    if [ ! -s "$llave" ]; then
        umask 077
        echo "base64:$(head -c 32 /dev/urandom | base64)" > "$llave"
    fi
    APP_KEY="$(cat "$llave")"
    export APP_KEY
fi

php artisan config:cache

# Solo la API migra; el worker arranca cuando la API ya está healthy.
if [ "$1" = "php-fpm" ]; then
    php artisan migrate --force --seed
fi

exec "$@"
