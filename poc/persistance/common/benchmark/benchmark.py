"""Time identical queries on every database. Usage: python <db>/benchmark.py [--rows N]"""
from __future__ import annotations

import argparse
import json
import statistics
import time

from common import db

QUERIES = ("point_by_id", "filter_category", "count_score", "email_lookup")


def measure(fn, repeats: int):
    samples = []
    for _ in range(repeats):
        start = time.perf_counter()
        fn()  # result is consumed inside db.run_query
        samples.append((time.perf_counter() - start) * 1000)
    return {
        "runs": repeats,
        "min_ms": round(min(samples), 3),
        "avg_ms": round(statistics.mean(samples), 3),
        "max_ms": round(max(samples), 3),
    }


def main(kind: str, argv=None) -> None:
    parser = argparse.ArgumentParser(description=f"Benchmark {kind}")
    parser.add_argument("--rows", type=int, default=2000)
    parser.add_argument("--repeats", type=int, default=3)
    parser.add_argument("--reset", action="store_true", help="recreate schema first")
    args = parser.parse_args(argv)
    if args.rows < db.POINT_ID + 1:
        parser.error("--rows must be at least 501 (probe id = 500)")

    if args.reset:
        db.reset(kind)

    conn = db.connect(kind)
    db.init_schema(kind, conn)
    db.reset_bench(kind, conn)
    db.insert_bench(kind, conn, db.bench_rows(args.rows))

    timings = {
        name: measure(lambda n=name: db.run_query(kind, conn, n), args.repeats)
        for name in QUERIES
    }

    # Show the effect of an index on the email lookup.
    email_before = timings["email_lookup"]
    db.create_email_index(kind, conn)
    email_after = measure(lambda: db.run_query(kind, conn, "email_lookup"), args.repeats)

    report = {
        "db": kind,
        "rows": args.rows,
        "queries": timings,
        "email_lookup_index": {
            "before_avg_ms": email_before["avg_ms"],
            "after_avg_ms": email_after["avg_ms"],
        },
    }
    db.close(kind, conn)
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Benchmark a database")
    parser.add_argument("kind", choices=("sqlite", "postgresql", "mysql", "mongodb"))
    ns, rest = parser.parse_known_args()
    main(ns.kind, rest)
