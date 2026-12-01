"""Paths, defaults and env overrides shared by every script.

Each setting can be overridden with an env var named <DB>_<SETTING>, e.g.
POSTGRES_PORT=5433, MYSQL_PASSWORD=secret, SQLITE_PATH=/tmp/poc.db.
"""
from __future__ import annotations

import os
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SQL_DIR = ROOT / "common" / "sql"
DATA_DIR = ROOT / "data"
BACKUP_DIR = ROOT / "backups"

DEFAULTS = {
    "sqlite": {"path": str(DATA_DIR / "poc.sqlite3")},
    "postgresql": {
        "host": "localhost", "port": "5432", "user": "poc",
        "password": "poc", "db": "poc", "scratch_db": "poc_restore",
    },
    "mysql": {
        "host": "localhost", "port": "3306", "user": "root",
        "password": "root", "db": "poc", "scratch_db": "poc_restore",
    },
    "mongodb": {
        "host": "localhost", "port": "27017", "user": "poc",
        "password": "root", "db": "poc", "auth_db": "admin",
        "scratch_db": "poc_restore",
    },
}


def settings(kind: str, **overrides):
    """Return config for *kind* with env vars and explicit overrides applied."""
    cfg = dict(DEFAULTS[kind])
    for key in cfg:
        value = os.getenv(f"{kind.upper()}_{key.upper()}")
        if value is not None:
            cfg[key] = value
    cfg.update(overrides)
    return cfg
