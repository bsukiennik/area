"""Create the schema and seed data. Usage: python <db>/init.py [--reset]"""
from __future__ import annotations

import argparse
import json

from common import db


def main(kind: str, argv=None) -> None:
    parser = argparse.ArgumentParser(description=f"Initialise {kind}")
    parser.add_argument("--reset", action="store_true", help="drop existing data first")
    args = parser.parse_args(argv)

    if args.reset:
        db.reset(kind)

    conn = db.connect(kind)
    db.init_schema(kind, conn)
    report = {
        "db": kind,
        "status": "PASS",
        "users": db.count(kind, conn, "users"),
        "bench_items": db.count(kind, conn, "bench_items"),
    }
    db.close(kind, conn)
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Initialise a database")
    parser.add_argument("kind", choices=("sqlite", "postgresql", "mysql", "mongodb"))
    ns, rest = parser.parse_known_args()
    main(ns.kind, rest)
