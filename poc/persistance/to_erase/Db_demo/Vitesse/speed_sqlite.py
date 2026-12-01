##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## speed_sqlite
##

import sqlite3
import time

N = 5000

def reset(db):
    db.execute("DROP TABLE IF EXISTS players")
    db.execute("CREATE TABLE players (name TEXT, score INT)")

def insert_all(db):
    for i in range(N):
        db.execute("INSERT INTO players VALUES (?, ?)", (f"player{i}", i))
        db.commit()

def read_all(db):
    db.execute("SELECT * FROM players").fetchall()

def chrono(name, func, db):
    start = time.perf_counter()
    func(db)
    print(f"{name} : {(time.perf_counter() - start) * 1000:.0f} ms")

def main():
    db = sqlite3.connect("speed.db")
    reset(db)
    chrono(f"{N} insertions", insert_all, db)
    chrono(f"Lecture de {N} lignes", read_all, db)

if __name__ == "__main__":
    main()