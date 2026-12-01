"""Dump -> restore into a scratch database -> compare row counts.

Server databases use their CLI tools *inside* the compose service, so no
client tools need to be installed on the host. SQLite uses Python directly.
"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import sqlite3
import subprocess
from pathlib import Path

from common import config, db

STAMP = dt.datetime.now(dt.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
SERVICES = {"postgresql": "postgres", "mysql": "mysql", "mongodb": "mongodb"}
TABLES = ("users", "bench_items")


def _compose(kind: str, *cmd: str):
    args = [
        "docker", "compose", "-f", str(config.ROOT / kind / "docker-compose.yml"),
        "exec", "-T",
    ]
    if kind == "mysql":  # avoid the "password on the command line" warning
        args += ["-e", f"MYSQL_PWD={config.settings(kind)['password']}"]
    return args + [SERVICES[kind], *cmd]


def _run(cmd, stdin=None):
    proc = subprocess.run(
        cmd, cwd=config.ROOT, input=stdin,
        stdout=subprocess.PIPE, stderr=subprocess.PIPE,
    )
    if proc.returncode:
        raise RuntimeError(
            f"{' '.join(cmd)} failed:\n{proc.stderr.decode(errors='replace')}"
        )
    return proc.stdout


def _counts(kind: str, scratch: bool = False):
    conn = db.connect(kind, scratch=scratch)
    counts = {table: db.count(kind, conn, table) for table in TABLES}
    db.close(kind, conn)
    return counts


# --------------------------------------------------------------------------- #
# per-backend dump + restore
# --------------------------------------------------------------------------- #

def _sqlite(cfg):
    config.BACKUP_DIR.mkdir(parents=True, exist_ok=True)
    out = config.BACKUP_DIR / f"sqlite_{STAMP}.db"
    source = sqlite3.connect(cfg["path"])
    target = sqlite3.connect(out)
    source.backup(target)
    target.close()
    source.close()

    scratch = Path(cfg["path"]).with_name("sqlite_restore.sqlite3")
    scratch.unlink(missing_ok=True)
    source = sqlite3.connect(out)
    target = sqlite3.connect(scratch)
    source.backup(target)
    target.close()
    source.close()
    return out


def _postgresql(cfg):
    user = cfg["user"]
    # No -f: pg_dump writes the custom-format archive to stdout.
    # ("-f -" would create a file literally named '-' inside the container.)
    data = _run(_compose("postgresql", "pg_dump", "-U", user, "-d", cfg["db"], "-Fc"))
    out = config.BACKUP_DIR / f"postgresql_{STAMP}.dump"
    out.write_bytes(data)

    scratch = cfg["scratch_db"]
    psql = _compose("postgresql", "psql", "-U", user, "-d", "postgres", "-c")
    _run(psql + [f"DROP DATABASE IF EXISTS {scratch};"])
    _run(psql + [f"CREATE DATABASE {scratch};"])
    _run(_compose("postgresql", "pg_restore", "-U", user, "-d", scratch,
                  "--no-owner", "--no-privileges"), stdin=data)
    return out


def _mysql(cfg):
    user = cfg["user"]
    data = _run(_compose("mysql", "mysqldump", "-u", user, cfg["db"]))
    out = config.BACKUP_DIR / f"mysql_{STAMP}.sql"
    out.write_bytes(data)

    scratch = cfg["scratch_db"]
    _run(_compose("mysql", "mysql", "-u", user, "-e",
                  f"DROP DATABASE IF EXISTS {scratch}; CREATE DATABASE {scratch};"))
    _run(_compose("mysql", "mysql", "-u", user, scratch), stdin=data)
    return out


def _mongodb(cfg):
    uri = db.mongo_uri(cfg)
    data = _run(_compose("mongodb", "mongodump", "--uri", uri,
                         "--db", cfg["db"], "--archive"))
    out = config.BACKUP_DIR / f"mongodb_{STAMP}.archive"
    out.write_bytes(data)

    scratch = cfg["scratch_db"]
    _run(_compose("mongodb", "mongorestore", "--uri", uri, "--archive", "--drop",
                  f"--nsFrom={cfg['db']}.*", f"--nsTo={scratch}.*"), stdin=data)
    return out


BACKENDS = {"sqlite": _sqlite, "postgresql": _postgresql,
            "mysql": _mysql, "mongodb": _mongodb}


def main(kind: str, argv=None) -> None:
    parser = argparse.ArgumentParser(description=f"Test backup/restore for {kind}")
    parser.add_argument("--reset", action="store_true", help="recreate schema first")
    args = parser.parse_args(argv)

    if args.reset:
        db.reset(kind)
    conn = db.connect(kind)
    db.init_schema(kind, conn)
    if db.count(kind, conn, "bench_items") == 0:
        db.insert_bench(kind, conn, db.bench_rows(100))
    db.close(kind, conn)

    source_counts = _counts(kind)
    config.BACKUP_DIR.mkdir(parents=True, exist_ok=True)
    out = BACKENDS[kind](config.settings(kind))
    restored_counts = _counts(kind, scratch=True)

    ok = out.exists() and out.stat().st_size > 0 and source_counts == restored_counts
    report = {
        "db": kind,
        "backup": str(out.relative_to(config.ROOT)),
        "bytes": out.stat().st_size,
        "source_counts": source_counts,
        "restored_counts": restored_counts,
        "status": "PASS" if ok else "FAIL",
    }
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Test backup/restore")
    parser.add_argument("kind", choices=tuple(BACKENDS))
    ns, rest = parser.parse_known_args()
    main(ns.kind, rest)
