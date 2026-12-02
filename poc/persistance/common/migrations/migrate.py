"""Apply the new-fields migration and verify it. Usage: python <db>/migrate.py"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import re

from common import config, db

EXPECTED = {"created_at", "is_active"}


def main(kind: str, argv=None) -> None:
    parser = argparse.ArgumentParser(description=f"Migrate {kind}")
    parser.add_argument("--reset", action="store_true", help="recreate schema first")
    args = parser.parse_args(argv)

    if args.reset:
        db.reset(kind)

    conn = db.connect(kind)
    db.init_schema(kind, conn)
    before = db.user_fields(kind, conn)

    if kind == "mongodb":
        # Schemaless: add the fields to existing documents with $set.
        missing = EXPECTED - set(before)
        if missing:
            db.collection(kind, conn, "users").update_many(
                {},
                {"$set": {"created_at": dt.datetime.now(dt.timezone.utc),
                          "is_active": True}},
            )
        applied = sorted(missing)
    else:
        applied = []
        for stmt in db.statements((config.SQL_DIR / "03_migration.sql").read_text()):
            match = re.search(r"ADD\s+COLUMN\s+(\w+)", stmt, re.IGNORECASE)
            column = match.group(1) if match else None
            if column and column in before:
                continue  # already migrated -> idempotent
            db.exec_sql(conn, stmt)
            if column:
                applied.append(column)

    after = db.user_fields(kind, conn)
    ok = EXPECTED.issubset(set(after))
    report = {
        "db": kind,
        "before": before,
        "applied": applied,
        "after": after,
        "status": "PASS" if ok else "FAIL",
    }
    db.close(kind, conn)
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Migrate a database")
    parser.add_argument("kind", choices=("sqlite", "postgresql", "mysql", "mongodb"))
    ns, rest = parser.parse_known_args()
    main(ns.kind, rest)
