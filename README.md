> **Entrega U4 T1:** el backend Laravel con Docker Compose esta en la carpeta [laravel](laravel/). Ejecute los comandos dentro de ella. La version anterior en Go se conserva en la rama version-go.

# SIGO-Taller · Sistema Integral de Gestión de Órdenes de Servicio Técnico de Vehículos

Sistema web completo (**React 19 + TypeScript + Tailwind CSS 4 + Go 1.27 + PostgreSQL 16**), replicando la arquitectura, seguridad, reglas transaccionales y lógica de negocio de **SIGO-Dental** adaptadas al flujo de trabajo de un taller automotriz.

## Arquitectura del Backend

```
backend/
├── main.go                       # Arranque, carga .env, migración/seed, worker de seguimiento
├── Dockerfile
├── go.mod
└── internal/
    ├── domain/                   # Reglas puras sin E/S (máquina de estados, cotizaciones, comisiones, Mod11)
    │   ├── domain.go
    │   └── domain_test.go
    ├── security/                 # bcrypt, JWT HS256, MFA TOTP (RFC 6238), AES-256-GCM, SHA-256
    │   ├── security.go
    │   └── security_test.go
    ├── bus/                      # Redis: caché de catálogo/dashboard y cola sigo:notify
    ├── db/                       # Pool pgx, migraciones embebidas y normalización JSON
    │   ├── db.go
    │   └── sql/
    │       ├── 01_schema.sql     # Tablas, índices GiST, triggers de inmutabilidad
    │       ├── 02_seed.sql       # Datos demo (sucursales, bahías, vehículos, órdenes, repuestos)
    │       └── 03_upgrades.sql   # Índices incrementales idempotentes
    └── api/                      # Capa HTTP REST, RBAC, auditoría inmutable, telemetría y Swagger
        ├── server.go             # Middleware, Ctx, mapeo de errores PostgreSQL, rate limiter
        ├── routes.go             # Registro de endpoints y control de acceso por rol
        ├── auth.go               # Login, MFA TOTP, cambio de contraseña, seed de usuarios
        ├── admin.go              # Usuarios, catálogos, settings, auditoría, respaldo
        ├── vehicles.go           # Clientes, vehículos, alertas mecánicas y archivos cifrados AES
        ├── orders.go             # Órdenes de servicio, flujo de 9 estados, checklists y notas firmadas
        ├── quotes.go             # Presupuestos, aprobación total/parcial/OTP y consumo de repuestos
        ├── inventory.go          # Repuestos, stock por sucursal, traslados, Kardex y kits
        ├── billing.go            # Facturación (clave 49 dígitos Mod11), pagos mixtos, caja ciega, comisiones
        ├── reports.go            # Dashboard, ingresos, órdenes por mecánico y stock valorado
        ├── notifier.go           # Notificaciones multicanal (email SMTP + simulador WhatsApp/SMS)
        ├── telemetry.go          # Latencia p50/p95 y conteo de errores por ruta
        ├── openapi.yaml          # Especificación OpenAPI 3.0
        └── api_test.go           # Pruebas de RBAC, MFA, errores PG y endpoints OpenAPI
```

## Flujo de Trabajo de Órdenes de Servicio

```
ingresado ─▶ en_diagnostico ─▶ presupuesto_enviado ─▶ aprobado ─▶ en_reparacion ─▶ control_calidad ─▶ listo_entrega ─▶ entregado
    │              │                    │                 │             │
    └──────────────┴────────────────────┴─────────────────┴─────────────┴──▶ cancelado
```

### Reglas de Negocio Garantizadas en Código y Base de Datos
- **RN-01 (Inmutabilidad):** Triggers `fn_protect_signed_notes`, `fn_protect_completed_quote_item` y `fn_protect_delivered_order` impiden modificar o borrar notas técnicas firmadas con SHA-256, ítems ejecutados u órdenes ya entregadas.
- **RN-02 (Caja ciega):** `GET /api/cash/current` no expone el monto teórico; se calcula y compara al ejecutar `POST /api/cash/close`.
- **RN-03 (Sin choques de bahía):** Restricción `EXCLUDE USING gist (bay_id WITH =, tstzrange(scheduled_start, scheduled_end, '[)') WITH &&)` en `service_orders`.
- **RF-14 (Kardex transaccional):** Al completar un ítem de repuesto o servicio con kit asociado, el stock de la sucursal se descuenta dentro de una transacción con bloqueo `FOR UPDATE`.
- **RNF-06 (Auditoría inmutable):** Trigger `trg_audit_immutable` impide alterar `audit_log`.

## Puesta en Marcha y Pruebas

### 1. Ejecutar pruebas unitarias y de integración
```bash
cd backend
go test -v -cover ./...
```
Para ejecutar las pruebas de integración contra una base PostgreSQL desechable:
```powershell
$env:TEST_DATABASE_URL="postgres://sigo:sigo_taller_2026@localhost:5436/sigo_test?sslmode=disable"
go test -v -cover ./...
```

### 2. Levantar Frontend + Backend + PostgreSQL con Docker
```bash
docker compose up --build
```
- **Aplicación Web (React + nginx):** `http://localhost:8081`
- **API Health:** `http://localhost:8080/api/health`
- **Swagger UI (OpenAPI 3.0):** `http://localhost:8080/api/docs`
- **Redis 7** (servicio `redis` en Compose): caché de catálogos y del tablero (`X-Cache: HIT|MISS`) y cola `sigo:notify`. El worker de la API saca los mensajes y envía la notificación; el request HTTP solo encola. Sin `REDIS_URL` la API envía en línea.

### 4. Prueba de carga
En proceso (no requiere Redis ni PostgreSQL):
```bash
cd backend
go test -v -run TestCargaSalud ./internal/api/
```
Contra el API levantado:
```bash
cd backend
go run ./cmd/loadtest -url http://localhost:8080/api/health -n 400 -c 20
```
El resultado de la corrida en proceso está en `docs/carga-resultado.txt`.

### 3. Cuentas de Demostración (contraseña: `Taller2026!`)
| Rol | Correo |
|---|---|
| Administrador | `admin@sigotaller.com` |
| Recepción / Caja | `recepcion@sigotaller.com` |
| Mecánico | `mecanico.torres@sigotaller.com` |
| Mecánico Electrónico | `mecanico.ramirez@sigotaller.com` |
| Bodega / Repuestos | `bodega@sigotaller.com` |
| Auditor | `auditor@sigotaller.com` |
