##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## speed_postgres
##

import time
import psycopg

N = 5000
def reset(db):
    db.execute("DROP TABLE IF EXISTS players")
    db.execute("CREATE TABLE players (name TEXT, score INT)")

def insert_all(db):
    for i in range(N):
        db.execute("INSERT INTO players VALUES (%s, %s)", (f"player{i}", i))

def read_all(db):
    db.execute("SELECT * FROM players").fetchall()

def chrono(name, func, db):
    start = time.perf_counter()
    func(db)
    print(f"{name} : {(time.perf_counter() - start) * 1000:.0f} ms")

def main():
    db = psycopg.connect("host=localhost user=postgres password=1234", autocommit=True)
    reset(db)
    chrono(f"{N} insertions", insert_all, db)
    chrono(f"Lecture de {N} lignes", read_all, db)

if __name__ == "__main__":
    main()