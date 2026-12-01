##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## main_mysql
##

import mysql.connector

def init_db(db):
    db.execute("CREATE DATABASE IF NOT EXISTS game")
    db.execute("USE game")
    db.execute("CREATE TABLE IF NOT EXISTS players (name TEXT, score INT)")

def ask_player():
    name = input("Nom : ")
    if not name:
        return None
    return name, int(input("Score : "))

def add_player(db, player):
    db.execute("INSERT INTO players VALUES (%s, %s)", player)

def show_players(db):
    db.execute("SELECT * FROM players")
    for name, score in db:
        print(name, score)

def main():
    db = mysql.connector.connect(host="localhost", user="root", password="1234", autocommit=True).cursor()
    init_db(db)
    player = ask_player()
    while player:
        add_player(db, player)
        player = ask_player()
    show_players(db)

if __name__ == "__main__":
    main()