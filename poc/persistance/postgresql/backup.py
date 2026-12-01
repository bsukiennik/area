#!/usr/bin/env python3
"""Test backup/restore for PostgreSQL.  Run from the project root: python postgresql/backup.py [--help]"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from common.backup.backup import main

if __name__ == "__main__":
    main("postgresql")
