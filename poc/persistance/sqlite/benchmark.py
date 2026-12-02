#!/usr/bin/env python3
"""Benchmark query times for SQLite.  Run from the project root: python sqlite/benchmark.py [--help]"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from common.benchmark.benchmark import main

if __name__ == "__main__":
    main("sqlite")
