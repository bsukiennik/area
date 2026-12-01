##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## security_mango
##

from pymongo import MongoClient
from pymongo.errors import PyMongoError

ATTEMPTS = (
    ("Toi (comme dans ton POC)", {}),
    ("Intrus (mauvais mot de passe)", {"username": "root", "password": "faux"}),
    ("Intrus (sans mot de passe)", {}),
)

def enter(login):
    client = MongoClient(**login, serverSelectionTimeoutMS=3000)
    client.game.players.count_documents({})
    client.close()

def attempt(name, login):
    try:
        enter(login)
        print(f"{name:<32}: ENTRÉ")
    except PyMongoError:
        print(f"{name:<32}: REFUSÉ")

def main():
    for name, login in ATTEMPTS:
        attempt(name, login)

if __name__ == "__main__":
    main()