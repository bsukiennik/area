##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## main_postgres
##

import psycopg

def init_db(db):
    db.execute("CREATE TABLE IF NOT EXISTS players (name TEXT, score INT)")

def ask_player():
    name = input("Nom : ")
    if not name:
        return None
    return name, int(input("Score : "))

def add_player(db, player):
    db.execute("INSERT INTO players VALUES (%s, %s)", player)

def show_players(db):
    for name, score in db.execute("SELECT * FROM players"):
        print(name, score)

def main():
    db = psycopg.connect("host=localhost user=postgres password=1234", autocommit=True)
    init_db(db)
    player = ask_player()
    while player:
        add_player(db, player)
        player = ask_player()
    show_players(db)

if __name__ == "__main__":
    main()