##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## users_mysql
##

import time
from concurrent.futures import ThreadPoolExecutor
import mysql.connector

USERS = (1, 10, 50)
INSERTS = 100

def connect():
    return mysql.connector.connect(host="localhost", user="root", password="1234", autocommit=True)

def reset():
    conn = connect()
    db = conn.cursor()
    db.execute("CREATE DATABASE IF NOT EXISTS multi")
    db.execute("DROP TABLE IF EXISTS multi.players")
    db.execute("CREATE TABLE multi.players (name TEXT, score INT)")
    conn.close()

def user(uid):
    conn = connect()
    db = conn.cursor()
    for i in range(INSERTS):
        db.execute("INSERT INTO multi.players VALUES (%s, %s)",(f"user{uid}", i))
    conn.close()

def run(users):
    reset()
    start = time.perf_counter()
    with ThreadPoolExecutor(users) as pool:
        list(pool.map(user, range(users)))
    elapsed = time.perf_counter() - start
    conn = connect()
    db = conn.cursor()
    db.execute("SELECT COUNT(*) FROM multi.players")
    total = db.fetchone()[0]
    print(f"{users:>2} utilisateurs : {elapsed * 1000:5.0f} ms, "f"{total / elapsed:5.0f} insertions/s, {total} lignes")

def main():
    for users in USERS:
        run(users)

if __name__ == "__main__":
    main()