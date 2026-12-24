# Etapa 1: compila extensiones e instala dependencias de producción
FROM php:8.3-fpm-alpine AS builder
RUN apk add --no-cache $PHPIZE_DEPS postgresql-dev unzip git \
 && docker-php-ext-install pdo_pgsql opcache \
 && pecl install redis \
 && docker-php-ext-enable redis
COPY --from=composer:2 /usr/bin/composer /usr/bin/composer
WORKDIR /var/www/html
COPY composer.json composer.lock ./
RUN composer install --no-dev --no-scripts --no-autoloader --prefer-dist --no-interaction
COPY . .
RUN composer dump-autoload --no-dev --optimize

# Etapa 2: servidor web sin root
FROM nginxinc/nginx-unprivileged:1.27-alpine AS web
COPY docker/nginx.conf /etc/nginx/conf.d/default.conf

# Etapa 3 (por defecto): runtime de la API y del worker
FROM php:8.3-fpm-alpine AS runtime
RUN apk add --no-cache libpq fcgi \
 && addgroup -S -g 10001 appuser \
 && adduser -S -D -u 10001 -G appuser appuser
COPY --from=builder /usr/local/lib/php/extensions/ /usr/local/lib/php/extensions/
COPY --from=builder /usr/local/etc/php/conf.d/ /usr/local/etc/php/conf.d/
WORKDIR /var/www/html
# El código queda como root (solo lectura para appuser)
COPY --from=builder /var/www/html ./
RUN chown -R appuser:appuser storage bootstrap/cache \
 && sed 's/\r$//' docker/entrypoint.sh > /usr/local/bin/entrypoint \
 && chmod 755 /usr/local/bin/entrypoint
USER appuser
ENTRYPOINT ["entrypoint"]
CMD ["php-fpm"]
