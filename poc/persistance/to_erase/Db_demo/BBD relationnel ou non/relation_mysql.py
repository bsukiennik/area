##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## relation_mysql
##

import mysql.connector

USERS = [(1, "Steve"), (2, "Alex")]
WORKFLOWS = [(1, 1, "GitHub -> Discord"), (2, 1, "Gmail -> Slack"),(3, 2, "Timer -> Discord")]

def setup(db):
    db.execute("CREATE DATABASE IF NOT EXISTS relation")
    db.execute("USE relation")
    db.execute("DROP TABLE IF EXISTS workflows")
    db.execute("DROP TABLE IF EXISTS users")
    db.execute("CREATE TABLE users (id INT PRIMARY KEY, name TEXT)")
    db.execute("CREATE TABLE workflows (id INT PRIMARY KEY, user_id INT, ""name TEXT, FOREIGN KEY (user_id) REFERENCES users(id) ""ON DELETE CASCADE)")
    db.executemany("INSERT INTO users VALUES (%s, %s)", USERS)
    db.executemany("INSERT INTO workflows VALUES (%s, %s, %s)", WORKFLOWS)

def join(db):
    db.execute("SELECT users.name, workflows.name FROM workflows ""JOIN users ON users.id = workflows.user_id")
    print(f"Jointure : {db.fetchall()}")

def broken_link(db):
    try:
        db.execute("INSERT INTO workflows VALUES (4, 999, 'Fantôme')")
        print("Workflow d'un user inexistant : ACCEPTÉ")
    except mysql.connector.IntegrityError:
        print("Workflow d'un user inexistant : REFUSÉ")

def delete_user(db):
    db.execute("DELETE FROM users WHERE id = 1")
    db.execute("SELECT COUNT(*) FROM workflows WHERE user_id = 1")
    print(f"Workflows de Steve après sa suppression : {db.fetchone()[0]}")

def main():
    conn = mysql.connector.connect(host="localhost", user="root", password="1234", autocommit=True)
    db = conn.cursor()
    setup(db)
    join(db)
    broken_link(db)
    delete_user(db)

if __name__ == "__main__":
    main()