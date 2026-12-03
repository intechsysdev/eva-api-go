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
