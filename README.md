# API en Go con configuración por variables de entorno

Pre-entrega de *APIs Rápidas y Concurrentes con Go* (Coderhouse).
Servidor HTTP refactorizado con manejo explícito de errores, configuración
centralizada y variables de entorno.

## Qué incluye
- `config.go`: `LoadConfig()` carga `.env` con godotenv (opcional), lee `PORT` y `DB_URL`, y devuelve un error claro si falta `DB_URL` o si `PORT` no es válido.
- `main.go`: llama a `LoadConfig()` al inicio y detiene el programa con `log.Fatalf` si falla; usa el puerto de la configuración y trata `http.ErrServerClosed` como cierre ordenado.
- `handlers.go`: `/` y `/health`, con estado y `Content-Type` explícitos.
- Tests: `config_test.go`, `handlers_test.go` y `server_test.go` (cierre ordenado del servidor y puerto ocupado).
- `.env.example`: nombres de variables sin valores reales. El `.env` está en `.gitignore`.

## Cómo correrlo
```bash
go mod download                  # descarga godotenv (ya declarado en go.mod y go.sum)
cp .env.example .env             # y completá PORT y DB_URL
go run .
go test ./...
```
Sin `DB_URL` el programa no inicia. Sin `PORT` usa 8080.

## Criterios de la consigna
| Criterio | Cómo se cumple |
|---|---|
| No inicia sin `DB_URL` | `LoadConfig` devuelve error y `main` hace `log.Fatalf` |
| Puerto dinámico | Se lee de `Config.Port` |
| Sin errores ignorados con `_` | Todos los errores se manejan |
| `.env.example` en el repo | Incluido |
| Retornos tempranos | Sin `if` anidados |
