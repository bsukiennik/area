"""Tiny adapter layer: every script uses the same calls for all four backends."""
from __future__ import annotations

import sqlite3
from pathlib import Path

from common import config

# Deterministic probe values used by the benchmark queries.
POINT_ID = 500
CATEGORY = 3
SCORE_THRESHOLD = 50
EMAIL = f"user{POINT_ID}@example.com"

MONGO_SEED = [
    {"id": 1, "name": "Alice", "email": "alice@example.com"},
    {"id": 2, "name": "Bob", "email": "bob@example.com"},
    {"id": 3, "name": "Carol", "email": "carol@example.com"},
]


# --------------------------------------------------------------------------- #
# connections
# --------------------------------------------------------------------------- #

def mongo_uri(cfg: dict) -> str:
    return (f"mongodb://{cfg['user']}:{cfg['password']}@{cfg['host']}:"
            f"{int(cfg['port'])}/?authSource={cfg['auth_db']}")


def connect(kind: str, scratch: bool = False):
    cfg = config.settings(kind)
    if scratch:
        if "scratch_db" in cfg:
            cfg["db"] = cfg["scratch_db"]
        if kind == "sqlite":
            cfg["path"] = str(Path(cfg["path"]).with_name("sqlite_restore.sqlite3"))

    if kind == "sqlite":
        Path(cfg["path"]).parent.mkdir(parents=True, exist_ok=True)
        conn = sqlite3.connect(cfg["path"])
        conn.row_factory = sqlite3.Row
        return conn

    if kind == "postgresql":
        import psycopg2
        return psycopg2.connect(
            host=cfg["host"], port=int(cfg["port"]), user=cfg["user"],
            password=cfg["password"], dbname=cfg["db"],
        )

    if kind == "mysql":
        import pymysql
        return pymysql.connect(
            host=cfg["host"], port=int(cfg["port"]), user=cfg["user"],
            password=cfg["password"], database=cfg["db"], autocommit=True,
        )

    if kind == "mongodb":
        from pymongo import MongoClient
        client = MongoClient(mongo_uri(cfg), serverSelectionTimeoutMS=3000)
        client.poc_db_name = cfg["db"]  # remember which DB we connected to
        return client

    raise ValueError(f"unknown database: {kind}")


def close(kind: str, conn) -> None:
    if kind != "mongodb":
        conn.commit()
    conn.close()


def collection(kind: str, conn, name: str):
    """Collection for MongoDB (keeps scratch/regular DB selection in one place)."""
    return conn[getattr(conn, "poc_db_name", config.settings(kind)["db"])][name]


# --------------------------------------------------------------------------- #
# sql helpers
# --------------------------------------------------------------------------- #

def statements(sql_text: str):
    """Yield SQL statements, ignoring -- comments."""
    for raw in sql_text.split(";"):
        body = "\n".join(
            line for line in raw.splitlines() if not line.strip().startswith("--")
        ).strip()
        if body:
            yield body


def placeholder(kind: str) -> str:
    return "?" if kind == "sqlite" else "%s"


def exec_sql(conn, sql: str, params=()):
    cur = conn.cursor()
    cur.execute(sql, params)
    conn.commit()
    return cur


def query_all(conn, sql: str, params=()):
    cur = conn.cursor()
    cur.execute(sql, params)
    return cur.fetchall()


# --------------------------------------------------------------------------- #
# schema / data operations
# --------------------------------------------------------------------------- #

def init_schema(kind: str, conn) -> None:
    """Create the base schema and seed a few users (idempotent)."""
    if kind == "mongodb":
        users = collection(kind, conn, "users")
        if users.count_documents({}) == 0:
            users.insert_many([dict(u) for u in MONGO_SEED])
        return
    for filename in ("01_init.sql", "02_tables.sql"):
        for stmt in statements((config.SQL_DIR / filename).read_text()):
            exec_sql(conn, stmt)


def reset(kind: str) -> None:
    """Drop everything so the next run starts clean (--reset)."""
    if kind == "sqlite":
        path = Path(config.settings(kind)["path"])
        path.unlink(missing_ok=True)
        Path(path).with_name("sqlite_restore.sqlite3").unlink(missing_ok=True)
        return
    conn = connect(kind)
    if kind == "mongodb":
        for name in ("users", "bench_items"):
            collection(kind, conn, name).drop()
        close(kind, conn)
        return
    for stmt in statements("DROP TABLE IF EXISTS users; DROP TABLE IF EXISTS bench_items;"):
        exec_sql(conn, stmt)
    close(kind, conn)


def user_fields(kind: str, conn):
    if kind == "mongodb":
        doc = collection(kind, conn, "users").find_one({}, {"_id": 0}) or {}
        return sorted(doc)
    if kind == "sqlite":
        return sorted(row[1] for row in query_all(conn, "PRAGMA table_info(users)"))
    # MySQL's information_schema also lists session pseudo-columns unless the
    # schema is pinned with DATABASE().
    schema_filter = "table_schema = DATABASE() AND " if kind == "mysql" else ""
    return sorted(
        row[0] for row in query_all(
            conn,
            "SELECT column_name FROM information_schema.columns "
            f"WHERE {schema_filter}table_name = 'users'",
        )
    )


def count(kind: str, conn, name: str) -> int:
    if kind == "mongodb":
        return collection(kind, conn, name).count_documents({})
    return query_all(conn, f"SELECT COUNT(*) FROM {name}")[0][0]


def reset_bench(kind: str, conn) -> None:
    if kind == "mongodb":
        collection(kind, conn, "bench_items").delete_many({})
    else:
        exec_sql(conn, "DELETE FROM bench_items")


def bench_rows(n: int):
    return [
        (i, f"user{i}", f"user{i}@example.com", i % 10, i % 100)
        for i in range(1, n + 1)
    ]


def insert_bench(kind: str, conn, rows) -> None:
    if kind == "mongodb":
        collection(kind, conn, "bench_items").insert_many(
            [
                {"id": r[0], "name": r[1], "email": r[2],
                 "category": r[3], "score": r[4]}
                for r in rows
            ]
        )
    else:
        cur = conn.cursor()
        cur.executemany(
            "INSERT INTO bench_items (id, name, email, category, score) "
            f"VALUES ({placeholder(kind)}, {placeholder(kind)}, "
            f"{placeholder(kind)}, {placeholder(kind)}, {placeholder(kind)})",
            rows,
        )
        conn.commit()


SQL_QUERIES = {
    "point_by_id": "SELECT * FROM bench_items WHERE id = %s",
    "filter_category": "SELECT * FROM bench_items WHERE category = %s",
    "count_score": "SELECT COUNT(*) FROM bench_items WHERE score > %s",
    "email_lookup": "SELECT * FROM bench_items WHERE email = %s",
}
PARAMS = {
    "point_by_id": (POINT_ID,),
    "filter_category": (CATEGORY,),
    "count_score": (SCORE_THRESHOLD,),
    "email_lookup": (EMAIL,),
}


def run_query(kind: str, conn, name: str):
    """Run one of the four probe queries and materialise the whole result."""
    if kind == "mongodb":
        coll = collection(kind, conn, "bench_items")
        if name == "point_by_id":
            return list(coll.find({"id": POINT_ID}, {"_id": 0}))
        if name == "filter_category":
            return list(coll.find({"category": CATEGORY}, {"_id": 0}))
        if name == "count_score":
            return coll.count_documents({"score": {"$gt": SCORE_THRESHOLD}})
        return list(coll.find({"email": EMAIL}, {"_id": 0}))

    cur = conn.cursor()
    cur.execute(SQL_QUERIES[name].replace("%s", placeholder(kind)), PARAMS[name])
    return cur.fetchall()


def create_email_index(kind: str, conn) -> None:
    if kind == "mongodb":
        collection(kind, conn, "bench_items").create_index("email")
        return
    if kind == "mysql":
        sql = "CREATE INDEX idx_bench_email ON bench_items(email)"
    else:
        sql = "CREATE INDEX IF NOT EXISTS idx_bench_email ON bench_items(email)"
    try:
        exec_sql(conn, sql)
    except Exception as exc:
        if kind != "mysql" or "duplicate" not in str(exc).lower():
            raise
