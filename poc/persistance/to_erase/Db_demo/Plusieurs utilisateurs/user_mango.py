##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## users_mango
##

import time
from concurrent.futures import ThreadPoolExecutor
from pymongo import MongoClient

USERS = (1, 10, 50)
INSERTS = 100

def reset():
    client = MongoClient()
    client.multi.players.drop()
    client.close()

def user(uid):
    client = MongoClient()
    for i in range(INSERTS):
        client.multi.players.insert_one({"name": f"user{uid}", "score": i})
    client.close()

def count():
    client = MongoClient()
    total = client.multi.players.count_documents({})
    client.close()
    return total

def run(users):
    reset()
    start = time.perf_counter()
    with ThreadPoolExecutor(users) as pool:
        list(pool.map(user, range(users)))
    elapsed = time.perf_counter() - start
    total = count()
    print(f"{users:>2} utilisateurs : {elapsed * 1000:5.0f} ms, "f"{total / elapsed:5.0f} insertions/s, {total} lignes")

def main():
    for users in USERS:
        run(users)

if __name__ == "__main__":
    main()