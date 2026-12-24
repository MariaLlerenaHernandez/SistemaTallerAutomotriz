# Auditoría: antes y después

"Antes" es la versión previa del sistema (backend en Go); la carpeta `laravel/` es su backend en Laravel.

| Hallazgo (antes) | Corrección (después) |
|---|---|
| Contraseña de PostgreSQL y secretos por defecto escritos en docker-compose.yml | `env_file`; solo `.env.example` en Git |
| PostgreSQL (5436) y Redis (6379) publicados al host | Solo `expose`, red interna |
| Redis sin contraseña | `requirepass` |
| Sin redes declaradas | Redes `publica` e `interna` |
| Sin política de reinicio | `restart: unless-stopped` |
| API sin healthcheck | `/up` por FastCGI |
| Sin worker separado | Servicio `worker` |

## Tamaño de la imagen de la API

| Medida | Referencia de una etapa | Multi-stage | Reducción |
|---|---|---|---|
| En disco | 1,32 GB | 196 MB | 85 % |
| Contenido | 341 MB | 44,3 MB | 87 % |
