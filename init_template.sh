#!/usr/bin/env bash
set -euo pipefail

if [[ ${1:-} == "" ]]; then
  echo "usage: ./init_template.sh <module_path> [app_name]" >&2
  exit 1
fi

MODULE="$1"
APP_NAME="${2:-Telegram Bot}"
ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
DEFAULT_MODULE="tgbotgotemplate"
DEFAULT_NAME="tg-bot-go-template"

slugify() {
  local raw="$1"
  raw="${raw##*/}"
  raw="${raw,,}"
  raw="${raw//_/-}"
  raw="$(echo "$raw" | sed -E 's/[^a-z0-9-]/-/g; s/-{2,}/-/g; s/^-//; s/-$//')"
  if [[ -z "$raw" ]]; then
    echo "$DEFAULT_NAME"
  else
    echo "$raw"
  fi
}

PROJECT_SLUG="$(slugify "$MODULE")"

cd "$ROOT_DIR"

ensure_gitignore_entry() {
  local entry="$1"
  if [[ -f .gitignore ]] && ! grep -qxF "$entry" .gitignore; then
    echo "$entry" >> .gitignore
  fi
}

echo "Setting Go module to '$MODULE'..."
sed -i "s|^module .*|module ${MODULE}|" go.mod

# Replace import paths throughout Go sources
find . -name '*.go' -not -path './.git/*' -print0 \
  | xargs -0 sed -i "s|${DEFAULT_MODULE}|${MODULE}|g"

# Replace template name in deploy and other files (skip .git); handle no matches safely
MATCHED_FILES=$(grep -rl --exclude-dir .git "$DEFAULT_NAME" . || true)
if [[ -n "$MATCHED_FILES" ]]; then
  echo "$MATCHED_FILES" | xargs sed -i "s|${DEFAULT_NAME}|${PROJECT_SLUG}|g"
fi

# Update README title
if [[ -f README.md ]]; then
  sed -i "1s|^# .*|# ${APP_NAME}|" README.md
fi

# Create .env if missing
if [[ ! -f .env ]]; then
  cp .env.example .env
fi

# Regenerate go.sum and tidy deps
if command -v go >/dev/null 2>&1; then
  go mod tidy
else
  echo "go command not found; skipped go mod tidy" >&2
fi

# Ignore local secrets going forward
ensure_gitignore_entry ".env"
ensure_gitignore_entry "deploy/*.env"

# Drop template git history so you can re-init in your project
if [[ -d .git ]]; then
  echo "Removing template .git directory..."
  rm -rf .git
fi

# Initialize a fresh repository for the new project so IDEs see a Git root
if command -v git >/dev/null 2>&1; then
  echo "Initializing new git repository..."
  git init
else
  echo "git command not found; skipped git init" >&2
fi

echo "Template initialization complete."
