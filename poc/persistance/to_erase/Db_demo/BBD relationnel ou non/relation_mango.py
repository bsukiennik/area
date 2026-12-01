##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## relation_mango
##

from pymongo import MongoClient
from pymongo.errors import PyMongoError

USERS = [(1, "Steve"), (2, "Alex")]
WORKFLOWS = [(1, 1, "GitHub -> Discord"), (2, 1, "Gmail -> Slack"),(3, 2, "Timer -> Discord")]
LOOKUP = {"$lookup": {"from": "users", "localField": "user_id","foreignField": "_id", "as": "user"}}

def setup(db):
    db.users.drop()
    db.workflows.drop()
    db.users.insert_many([{"_id": i, "name": n} for i, n in USERS])
    db.workflows.insert_many([{"_id": i, "user_id": u, "name": n} for i, u, n in WORKFLOWS])

def join(db):
    rows = [(w["user"][0]["name"], w["name"]) for w in db.workflows.aggregate([LOOKUP])]
    print(f"Jointure : {rows}")

def broken_link(db):
    try:
        db.workflows.insert_one({"_id": 4, "user_id": 999, "name": "Fantôme"})
        print("Workflow d'un user inexistant : ACCEPTÉ")
    except PyMongoError:
        print("Workflow d'un user inexistant : REFUSÉ")

def delete_user(db):
    db.users.delete_one({"_id": 1})
    left = db.workflows.count_documents({"user_id": 1})
    print(f"Workflows de Steve après sa suppression : {left}")

def main():
    db = MongoClient().relation
    setup(db)
    join(db)
    broken_link(db)
    delete_user(db)

if __name__ == "__main__":
    main()