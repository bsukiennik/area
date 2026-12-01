##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## speed_mysql
##

import time
import mysql.connector

N = 5000

def reset(db):
    db.execute("CREATE DATABASE IF NOT EXISTS speed")
    db.execute("USE speed")
    db.execute("DROP TABLE IF EXISTS players")
    db.execute("CREATE TABLE players (name TEXT, score INT)")

def insert_all(db):
    for i in range(N):
        db.execute("INSERT INTO players VALUES (%s, %s)", (f"player{i}", i))

def read_all(db):
    db.execute("SELECT * FROM players")
    db.fetchall()

def chrono(name, func, db):
    start = time.perf_counter()
    func(db)
    print(f"{name} : {(time.perf_counter() - start) * 1000:.0f} ms")

def main():
    conn = mysql.connector.connect(host="localhost", user="root", password="1234", autocommit=True)
    db = conn.cursor()
    reset(db)
    chrono(f"{N} insertions", insert_all, db)
    chrono(f"Lecture de {N} lignes", read_all, db)

if __name__ == "__main__":
    main()