# Development

Short guide to extend the template safely.

## Local Run
- Copy `.env.example` → `.env`; set `TG_BOT_TOKEN` and `ACTIVATION_KEY`.
- `go run cmd/bot/main.go`.
- Optional: set `LOGGER_BOT_TOKEN` + `ADMIN_ID` to forward errors via the logger bot.

## Code Structure
- Entrypoint: `cmd/bot/main.go` wires config, logger, bot, and command handlers.
- Core: `internal/core` (config via cleanenv; logger with optional bot).
- Domain: `internal/feat` (user service stub), `internal/repo` (GORM repos), `internal/session` (in-memory cache), `internal/fsm` (per-user auth FSM), `internal/text` (reply strings).
- Handlers: `internal/handler` (commands `/start`, `/key`, message dispatcher, keyboard stubs), middleware (`auth`, `admin`).
- Persistence: `internal/db` opens SQLite (file from `DB_FILE_NAME`) with retries + automigration of `models.User`.

## Working Rules
- Run `gofmt` on edited Go files.
- Keep Telegram IDs as `int64` in signatures.
- Add DB fields with explicit GORM tags/defaults in `models` and migration via GORM.
- Keep DB access inside `internal/repo`.
- Use `logger.AppLogger` (no fmt.Println).
- Update `.env.example`, `README.md`, and `PROMT_INSTRUCTIONS` when behavior or envs change.

## Tests
- Prefer table tests in package-local `_test.go` files.
- Run `go test ./...` when logic changes (may require writeable `$GOCACHE`).

## Docker & Deploy
- Compose file: `deploy/docker-compose.yml` mounts `../data/bot.db` and sets `IS_DOCKERIZED=true`.
- Image built via `deploy/Dockerfile`; entrypoint is the built binary `bot`.
- `deploy/deploy.sh` rsyncs to the VPS in `deploy/deploy.env`, installs Docker/Compose if missing, then builds & starts.
