# Telegram Bot Template

Go 1.25 starter using Telebot v4 with minimal wiring for config, logging, auth gate, FSM, and persistence stubs. Use it as a base to build feature bots without redoing setup.

## 🧱 Tech stack

- **Go 1.25** – primary language.
- **Telebot v4** – Telegram framework.
- **Looplab FSM** – FSM.
- **GORM + sqlite driver** – persistence layer for chats and forward-mode settings (`gorm.io/gorm`, `gorm.io/driver/sqlite`).
- **SQLite** – lightweight storage for bot data.
- **cleanenv** – loads `.env` file.

## Quick Start
0. Make the init script executable (`chmod +x ./init_template.sh`), 
   then run `./init_template.sh <module_path> [app_name]` once.
   `module_path` is your desired Go import path (e.g., `github.com/you/app`), and `app_name` only changes the README title. Remove this note afterward.
1. Fill `.env` (already tracked) with `TG_BOT_TOKEN` and `ACTIVATION_KEY`; optional: `LOGGER_BOT_TOKEN`, `ADMIN_ID`, `DB_FILE_NAME`, `IS_DEBUG`.
2. For Docker/compose, set secrets in `deploy/prod.env` (also tracked as a template).
3. Run locally: `go run cmd/bot/main.go`.
4. Try commands:
   - `/start` — sends the start message + main menu keyboard stub.
   - `/key` — prompts for activation key when the user is not yet registered. On success adds the user and returns to the main menu.

## Project Layout
- `cmd/bot`: application entrypoint and basic command handlers for local runs.
- `internal/core`: config loading (`cleanenv`), logger (optional logger bot), placeholder constants.
- `internal/db`: SQLite connection with retry + automigration for `models.User`.
- `internal/feat/user`: user service that caches sessions and persists users via repo.
- `internal/repo`: GORM repositories (`UserRepo`).
- `internal/session`: in-memory session store keyed by Telegram user ID.
- `internal/fsm`: per-user FSM (initial → awaiting_key → initial) backing auth flow.
- `internal/handler`: command handlers (`/start`, `/key`), message dispatcher, keyboard stubs, auth/admin middleware.
- `internal/text`: reply strings stub.
- `models`: shared types (`User`).
- `deploy`: Dockerfile, compose, envs (including `deploy/prod.env` template), and rsync-based deploy script.

## Environment Variables
- `TG_BOT_TOKEN` (required) — Telegram bot token.
- `ACTIVATION_KEY` (required) — secret users must enter via `/key` to be registered.
- `LOGGER_BOT_TOKEN` (optional) — token for a separate logger bot; used when `ADMIN_ID` is set.
- `ADMIN_ID` (optional) — Telegram user ID that receives logger bot errors and is used by admin middleware.
- `DB_FILE_NAME` (optional, default `./data/bot.db`) — SQLite file path for the bot database.
- `IS_DEBUG` (optional, default `false`) — enables debug logging.
- `IS_DOCKERIZED` (set internally by compose) — skips reading local `.env` when `true`.

## Running with Docker
- Build and start: `docker-compose -f deploy/docker-compose.yml up -d` (uses `deploy/prod.env`).
- Data volume: `../data/bot.db` is mounted into the container.

## Development Notes
- Format Go changes with `gofmt`.
- Add new envs to `.env.example`, `.env` template, and docs.
- `init_template.sh` will add `.env` and `deploy/prod.env` to `.gitignore` after you personalize the template, so they won’t be tracked in your own project.
- Extend handlers in `internal/handler`, business logic in `internal/feat`, and storage in `internal/repo`.
- Use package-local tests; run `go test ./...`.

## 📁 Project commands
Makefile included.

### Build:
```bash
make build
```
### Run locally:
```bash
make run
```
### Tidy dependencies:
```bash
make tidy
```

## 🚀 VPS Deployment

This guide shows how to deploy the bot on a fresh Ubuntu VPS using Docker.
All deployment assets (compose file, helper script, Dockerfile, and env templates) live under `deploy/`.

1. Create prod.env with and other constants:
```env
DB_FILE_NAME=/app/data/bot.db
```

2. Create `deploy/prod.env` (if you need to override the defaults above) and `deploy/deploy.env`, then run the deploy helper from the repo root:
```
sudo chmod +x deploy/deploy.sh && make deploy
```
