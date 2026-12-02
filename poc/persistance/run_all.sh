#!/usr/bin/env bash
# Full POC run: start each stack, init, migrate, backup, benchmark.
# Usage: ./run_all.sh [sqlite postgresql mysql mongodb]
set -euo pipefail
cd "$(dirname "$0")"
PY=${PYTHON:-.venv/bin/python}
DBS="${1:-sqlite postgresql mysql mongodb}"

for db in $DBS; do
  echo "==================== $db ===================="
  if [ "$db" != "sqlite" ]; then
    docker compose -f "$db/docker-compose.yml" up -d --wait
  fi
  "$PY" "$db/init.py" --reset
  "$PY" "$db/migrate.py"
  "$PY" "$db/backup.py"
  "$PY" "$db/benchmark.py" --rows 2000 --repeats 3
done
