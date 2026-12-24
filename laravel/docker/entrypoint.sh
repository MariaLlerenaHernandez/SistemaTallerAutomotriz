#!/bin/sh
set -e

# APP_KEY se inyecta desde .env; sin ella no se arranca.
if [ -z "$APP_KEY" ]; then
    echo "ERROR: define APP_KEY en el archivo .env" >&2
    exit 1
fi

php artisan config:cache

# Solo la API migra; el worker arranca cuando la API ya está healthy.
if [ "$1" = "php-fpm" ]; then
    php artisan migrate --force --seed
fi

exec "$@"
