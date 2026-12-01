##
## EPITECH PROJECT, 2026
## db_demo
## File description:
## security_mysql
##

import mysql.connector

ATTEMPTS = (
    ("Toi (bon mot de passe)", "1234"),
    ("Intrus (mauvais mot de passe)", "faux"),
    ("Intrus (sans mot de passe)", ""),
)

def enter(password):
    conn = mysql.connector.connect(host="localhost", user="root", password=password)
    db = conn.cursor()
    db.execute("SELECT 1")
    db.fetchall()
    conn.close()

def attempt(name, password):
    try:
        enter(password)
        print(f"{name:<32}: ENTRÉ")
    except mysql.connector.Error:
        print(f"{name:<32}: REFUSÉ")

def main():
    for name, password in ATTEMPTS:
        attempt(name, password)

if __name__ == "__main__":
    main()