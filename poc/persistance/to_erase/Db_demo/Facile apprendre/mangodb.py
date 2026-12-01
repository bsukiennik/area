##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## main_mongo
##

from pymongo import MongoClient

def ask_player():
    name = input("Nom : ")
    if not name:
        return None
    return name, int(input("Score : "))

def add_player(db, player):
    db.insert_one({"name": player[0], "score": player[1]})

def show_players(db):
    for player in db.find():
        print(player["name"], player["score"])

def main():
    db = MongoClient().game.players
    player = ask_player()
    while player:
        add_player(db, player)
        player = ask_player()
    show_players(db)

if __name__ == "__main__":
    main()