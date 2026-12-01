##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## users_postgree
##

import time
from concurrent.futures import ThreadPoolExecutor

import psycopg

USERS = (1, 10, 50)
INSERTS = 100


def connect():
    return psycopg.connect("host=localhost user=postgres password=1234", autocommit=True)

def reset():
    db = connect()
    db.execute("DROP TABLE IF EXISTS players")
    db.execute("CREATE TABLE players (name TEXT, score INT)")
    db.close()

def user(uid):
    db = connect()
    for i in range(INSERTS):
        db.execute("INSERT INTO players VALUES (%s, %s)", (f"user{uid}", i))
    db.close()

def run(users):
    reset()
    start = time.perf_counter()
    with ThreadPoolExecutor(users) as pool:
        list(pool.map(user, range(users)))
    elapsed = time.perf_counter() - start
    total = connect().execute("SELECT COUNT(*) FROM players").fetchone()[0]
    print(f"{users:>2} utilisateurs : {elapsed * 1000:5.0f} ms, "f"{total / elapsed:5.0f} insertions/s, {total} lignes")

def main():
    for users in USERS:
        run(users)

if __name__ == "__main__":
    main()