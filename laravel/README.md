# SIGO-Taller · API Laravel multitenant

Órdenes de servicio ("pedidos") para varios talleres. Laravel 13, Sanctum, PostgreSQL 16, Redis 7 y colas para correo y PDF.

## Arquitectura de red y puertos

```mermaid
flowchart LR
    host["Host / navegador"]

    subgraph publica["Red publica (bridge)"]
        web["web: Nginx :8080"]
    end

    subgraph interna["Red interna (bridge, internal)"]
        api["api: PHP-FPM :9000"]
        worker["worker: queue:work"]
        db[("db: PostgreSQL :5432")]
        redis[("redis: Redis :6379")]
    end

    host -->|"puerto 8000"| web
    web -->|"FastCGI 9000"| api
    api --> db
    api --> redis
    worker --> db
    worker --> redis

    db --- pg[/"volumen pg_data"/]
    redis --- rd[/"volumen redis_data"/]
    api --- app[/"volumen app_data"/]
    worker --- app
```

Solo `web` publica un puerto al host (también está conectado a la red interna). Volúmenes: `pg_data`, `redis_data` y `app_data` (PDF).

## Despliegue en una máquina limpia

Requisitos: Git y Docker con Docker Compose.

1. Clonar y crear el archivo de variables:

```bash
git clone https://github.com/MariaLlerenaHernandez/SistemaTallerAutomotriz.git
cd SistemaTallerAutomotriz/laravel
cp .env.example .env
```

2. Generar la clave de la aplicación:

```bash
docker run --rm php:8.3-cli-alpine php -r "echo 'base64:'.base64_encode(random_bytes(32)).PHP_EOL;"
```

3. Editar `.env`: pegar la clave en `APP_KEY=` y cambiar `DB_PASSWORD`, `REDIS_PASSWORD` y `DEMO_PASSWORD`.

4. Levantar y probar:

```bash
docker compose up -d --build
docker compose ps
docker compose exec api php scripts/e2e.php
```

Esperar a que los servicios estén `healthy` antes de la prueba (`worker` puede tardar unos segundos).

## Verificaciones

```bash
docker compose ps
docker compose logs -f worker
docker compose stats --no-stream
docker compose exec api sh -c "whoami; id"
docker compose exec worker sh -c "whoami; id"
docker compose exec api php artisan migrate:status
```

Puertos cerrados desde el host (PowerShell, ambos deben dar `False`):

```powershell
Test-NetConnection localhost -Port 5432
Test-NetConnection localhost -Port 6379
```

Si el host tiene su propio PostgreSQL o Redis, detenerlo antes de la prueba.

Persistencia (usar el número de pedido que imprimió la prueba):

```bash
docker compose down
docker compose up -d --wait
docker compose exec api php scripts/e2e.php ver 1
```

Reinicio automático (`docker compose kill` cuenta como parada manual):

```bash
docker compose exec api sh -c "kill 1"
docker compose ps
docker inspect -f "{{.RestartCount}}" sigo-laravel-api-1
```

La comparación de tamaño de imagen está en [docs/AUDITORIA.md](docs/AUDITORIA.md).

## Endpoints

Cuentas: `admin@`, `recepcion@` y `mecanico@` + `autotech.test` o `pacifico.test`; clave `DEMO_PASSWORD`.

| Método | Ruta | Roles |
|---|---|---|
| POST | /login (`tenant`, `email`, `password`) | público |
| POST | /logout | todos |
| GET / POST | /vehiculos | POST: admin, recepcion |
| GET / POST | /pedidos | POST: admin, recepcion |
| GET | /pedidos/{id}, /pedidos/{id}/pdf | todos |
| PUT | /pedidos/{id}/estado | admin, mecanico |
| GET | /up | público |

Estados: ingresado → en_diagnostico → en_reparacion → listo_entrega → entregado (cancelable antes de listo_entrega).

## Aislamiento entre talleres

Cada consulta se filtra por `tenant_id` (scope global) y la base exige llaves foráneas compuestas `(id, tenant_id)`.