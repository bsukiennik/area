#!/usr/bin/env python3
"""Apply the migration to PostgreSQL.  Run from the project root: python postgresql/migrate.py [--help]"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from common.migrations.migrate import main

if __name__ == "__main__":
    main("postgresql")
