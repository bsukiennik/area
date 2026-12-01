#!/usr/bin/env python3
"""Initialise MongoDB.  Run from the project root: python mongodb/init.py [--help]"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from common.init import main

if __name__ == "__main__":
    main("mongodb")
