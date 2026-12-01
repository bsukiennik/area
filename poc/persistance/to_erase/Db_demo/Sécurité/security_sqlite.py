##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## security_sqlite
##

import sqlite3

ATTEMPTS = (
    "Toi (comme dans ton POC)",
    "Intrus (sans mot de passe)",
)

def enter():
    db = sqlite3.connect("game.db")
    db.execute("SELECT * FROM sqlite_master").fetchall()
    db.close()

def attempt(name):
    try:
        enter()
        print(f"{name:<32}: ENTRÉ")
    except sqlite3.Error:
        print(f"{name:<32}: REFUSÉ")

def main():
    for name in ATTEMPTS:
        attempt(name)

if __name__ == "__main__":
    main()