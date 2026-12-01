#!/usr/bin/env bash
# Create a local virtualenv with all drivers.
set -euo pipefail
cd "$(dirname "$0")"
python3 -m venv .venv
.venv/bin/pip install --quiet --upgrade pip
.venv/bin/pip install --quiet -r requirements.txt
echo "Ready. Use .venv/bin/python <db>/<script>.py"
