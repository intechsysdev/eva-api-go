# eva-api-go

Esqueleto de proyecto en Go para conectar e integrar una API origen con una API destino.

## Estructura del proyecto

```text
eva-api-go/
├── cmd/
│   └── api/
│       └── main.go              # Punto de entrada, inyección de dependencias y graceful shutdown
├── internal/
│   ├── client/
│   │   ├── httpclient.go        # Cliente HTTP base reutilizable (timeouts, headers, JSON)
│   │   ├── source/client.go     # Cliente para la API Origen (API A)
│   │   └── target/client.go     # Cliente para la API Destino (API B)
│   ├── config/
│   │   └── config.go            # Carga de variables de entorno (.env)
│   ├── domain/
│   │   └── models.go            # Modelos y DTOs entre ambas APIs
│   ├── handler/
│   │   ├── health.go            # Endpoint /health
│   │   └── bridge.go            # Endpoints HTTP que disparan la sincronización
│   ├── middleware/
│   │   ├── logging.go           # Logging estructurado con log/slog
│   │   └── recovery.go          # Recuperación ante panics
│   ├── router/
│   │   └── router.go            # Definición de rutas con chi
│   └── service/
│       └── sync_service.go      # Lógica de orquestación y transformación entre APIs
├── .env.example                 # Plantilla de variables de entorno
├── .gitignore
├── go.mod
└── Makefile
```

## Dependencias principales

- `github.com/go-chi/chi/v5`: Router HTTP ligero y compatible con `net/http`.
- `github.com/joho/godotenv`: Carga de variables de entorno desde `.env` en desarrollo.
- Biblioteca estándar de Go (`net/http`, `log/slog`, `encoding/json`).

## Primeros pasos

1. Instalar Go (>= 1.23) desde [go.dev](https://go.dev/dl/) o con Homebrew (`brew install go`).
2. Descargar dependencias y generar `go.sum`:
   ```bash
   make tidy
   ```
3. Crear el archivo `.env` a partir de la plantilla:
   ```bash
   cp .env.example .env
   ```
4. Ejecutar el servidor:
   ```bash
   make run
   ```

## Puente del callback de WhatsApp (Gupshup → EVA)

Gupshup no acepta la IP de los servidores de EVA para el callback. Este servicio
corre en otro servidor, recibe el callback y lo reenvía al API de EVA
(NewVersion / Migracion.Api) **con el mismo payload**: el cuerpo pasa byte por
byte, sin deserializarlo.

| Ruta en este servicio | Qué hace |
|---|---|
| `POST /api/WhatsApp/callback` (también en minúsculas) | Reenvía a `{destino}/api/WhatsApp/callback` y devuelve a Gupshup la misma respuesta (código y cuerpo) del API de EVA. |
| `GET /api/WhatsApp/callback` | Responde 200 a la verificación de la URL que hace Gupshup. |
| `GET /health` | Estado del servicio. |

En Gupshup basta con cambiar el servidor de la URL del callback:
`https://<servidor-go>/api/WhatsApp/callback` (más `?token=...` si se usa `CALLBACK_TOKEN`).

**Destino.** `CALLBACK_TARGET_URL` es el API de EVA por defecto. Con
`CALLBACK_ROUTES` (`57=https://...;51=https://...`) cada indicativo de país va a
su propio servidor, igual que hace Seguridad.API con los tenants. El indicativo
se lee de `payload.sender.country_code` (o `payload.payload.sender.country_code`).

**Respuestas a Gupshup.**

- El API de EVA respondió: se devuelve su código y su cuerpo tal cual.
- El API de EVA no respondió (caído o timeout): `502`, para que Gupshup reintente.
- No hay destino para ese indicativo: `200` con el motivo, para que Gupshup no reintente sin fin.
- POST vacío (prueba de la URL): `200` sin reenviar.

Cada reenvío queda en el log (JSON por stdout) con destino, indicativo, código y
duración; si el API de EVA responde error, también el payload recibido.
