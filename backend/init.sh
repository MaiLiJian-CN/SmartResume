#!/usr/bin/env bash
set -euo pipefail

# SmartResume init helper:
# - Creates/initializes MySQL schema `smart_resume`
# - Applies SQL migrations in backend/storage/migrations/
# - Seeds resume templates
#
# Usage:
#   DB_USER=many DB_PASS=Welcome12 ./init.sh
# Optional:
#   DB_HOST=127.0.0.1 DB_PORT=3306 DB_NAME=smart_resume

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MIG_DIR="$ROOT_DIR/backend/storage/migrations"

DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-root}"
DB_PASS="${DB_PASS:-123456}"
DB_NAME="${DB_NAME:-smart_resume}"

if [[ -z "$DB_PASS" ]]; then
  echo "DB_PASS is required. Example: DB_USER=root DB_PASS=123456 ./init.sh" >&2
  exit 1
fi

export MYSQL_PWD="$DB_PASS"

echo "==> MySQL: ${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
echo "==> Apply migrations from: ${MIG_DIR}"

mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -e "CREATE DATABASE IF NOT EXISTS \`${DB_NAME}\` DEFAULT CHARSET utf8mb4;"

for f in $(ls -1 "$MIG_DIR"/*.sql | sort); do
  echo "==> migrate: $(basename "$f")"
  mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" < "$f"
done

echo "==> seed templates"
cd "$ROOT_DIR/backend"
GOCACHE="${GOCACHE:-/tmp/go-cache}" GOTMPDIR="${GOTMPDIR:-/tmp}" go run ./cmd/seed_templates --dir ./storage/templates >/dev/null

echo "==> done"
echo "Next:"
echo "  1) backend env: edit backend/.env (MYSQL_DSN/JWT_SECRET/PUBLIC_BASE_URL)"
echo "  2) start: ./smartset.sh start"

