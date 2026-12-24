# SIGO-Taller · API Laravel multitenant

Órdenes de servicio ("pedidos") para varios talleres. Laravel 13, Sanctum, PostgreSQL 16, Redis 7, colas para correo y PDF.

## Arquitectura de red

```mermaid
flowchart LR
  H[Host] -- ":8000" --> W[web · Nginx]
  subgraph interna["red bridge interna (sin salida)"]
    W -- ":9000" --> A[api · PHP-FPM]
    A --> P[(db :5432)]
    A --> R[(redis :6379)]
    K[worker] --> R
    K --> P
  end
```

Solo `web` publica un puerto. Volúmenes: `pg_data`, `redis_data`, `app_data` (PDF y APP_KEY).

## Despliegue en una máquina limpia

```bash
git clone <URL>
cd <carpeta-del-repositorio>/laravel
cp .env.example .env          # en PowerShell: copy .env.example .env
docker compose up -d --build
docker compose ps             # esperar a que estén healthy
docker compose exec api php scripts/e2e.php
```

## Verificaciones (capturas)

```bash
docker compose ps
docker compose logs -f worker
docker compose stats --no-stream
docker compose exec api sh -c "whoami; id"
docker compose exec worker sh -c "whoami; id"
docker compose exec api php artisan migrate:status
```

Puertos cerrados desde el host (ambos deben fallar):

```powershell
Test-NetConnection localhost -Port 5432
Test-NetConnection localhost -Port 6379
```

Si el host tiene su propio PostgreSQL o Redis instalado, ese puerto responderá: deténgalo antes de la prueba.

Persistencia (usar el número de pedido que imprimió la prueba):

```bash
docker compose down
docker compose up -d --wait
docker compose exec api php scripts/e2e.php ver 1
```

Reinicio automático (`docker compose kill` no sirve: cuenta como parada manual):

```bash
docker compose exec api sh -c "kill 1"
docker compose ps
docker inspect -f "{{.RestartCount}}" sigo-laravel-api-1
```

Tamaño de imagen (una sola etapa con herramientas frente a la final):

```bash
docker build --target builder -t sigo-builder .
docker images
```

## Endpoints

Cuentas: `admin@`, `recepcion@`, `mecanico@` + `autotech.test` o `pacifico.test`; clave `DEMO_PASSWORD`.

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
