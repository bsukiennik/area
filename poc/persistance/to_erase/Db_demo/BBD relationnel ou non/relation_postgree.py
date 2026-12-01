##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## relation_postgree
##

import psycopg

USERS = [(1, "Steve"), (2, "Alex")]
WORKFLOWS = [(1, 1, "GitHub -> Discord"), (2, 1, "Gmail -> Slack"),(3, 2, "Timer -> Discord")]

def setup(db):
    db.execute("DROP TABLE IF EXISTS workflows")
    db.execute("DROP TABLE IF EXISTS users")
    db.execute("CREATE TABLE users (id INT PRIMARY KEY, name TEXT)")
    db.execute("CREATE TABLE workflows (id INT PRIMARY KEY, user_id INT, ""name TEXT, FOREIGN KEY (user_id) REFERENCES users(id) ""ON DELETE CASCADE)")
    db.cursor().executemany("INSERT INTO users VALUES (%s, %s)", USERS)
    db.cursor().executemany("INSERT INTO workflows VALUES (%s, %s, %s)", WORKFLOWS)


def join(db):
    rows = db.execute("SELECT users.name, workflows.name FROM workflows ""JOIN users ON users.id = workflows.user_id").fetchall()
    print(f"Jointure : {rows}")


def broken_link(db):
    try:
        db.execute("INSERT INTO workflows VALUES (4, 999, 'Fantôme')")
        print("Workflow d'un user inexistant : ACCEPTÉ")
    except psycopg.IntegrityError:
        print("Workflow d'un user inexistant : REFUSÉ")


def delete_user(db):
    db.execute("DELETE FROM users WHERE id = 1")
    left = db.execute("SELECT COUNT(*) FROM workflows WHERE user_id = 1")
    print(f"Workflows de Steve après sa suppression : {left.fetchone()[0]}")

def main():
    db = psycopg.connect("host=localhost user=postgres password=1234", autocommit=True)
    setup(db)
    join(db)
    broken_link(db)
    delete_user(db)

if __name__ == "__main__":
    main()