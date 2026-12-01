##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## main_sqlite
##

import sqlite3

def init_db(db):
    db.execute("CREATE TABLE IF NOT EXISTS players (name TEXT, score INT)")

def ask_player():
    name = input("Nom : ")
    if not name:
        return None
    return name, int(input("Score : "))

def add_player(db, player):
    db.execute("INSERT INTO players VALUES (?, ?)", player)
    db.commit()

def show_players(db):
    for name, score in db.execute("SELECT * FROM players"):
        print(name, score)

def main():
    db = sqlite3.connect("game.db")
    init_db(db)
    player = ask_player()
    while player:
        add_player(db, player)
        player = ask_player()
    show_players(db)

if __name__ == "__main__":
    main()