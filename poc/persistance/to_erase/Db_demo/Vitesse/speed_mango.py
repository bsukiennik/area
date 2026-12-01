##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## speed_mongo
##

import time
from pymongo import MongoClient

N = 5000

def reset(db):
    db.drop()

def insert_all(db):
    for i in range(N):
        db.insert_one({"name": f"player{i}", "score": i})

def read_all(db):
    list(db.find())

def chrono(name, func, db):
    start = time.perf_counter()
    func(db)
    print(f"{name} : {(time.perf_counter() - start) * 1000:.0f} ms")

def main():
    db = MongoClient().speed.players
    reset(db)
    chrono(f"{N} insertions", insert_all, db)
    chrono(f"Lecture de {N} lignes", read_all, db)

if __name__ == "__main__":
    main()