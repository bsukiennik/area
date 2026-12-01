# POC Mangodb, PostgreSQL, MySQL, SQLite.

# Facilité à apprendre.
Comparaison de la lecture.

|                       | SQLite                              | PostgreSQL                            | MySQL                                 | MongoDB                                |
|-----------------------|-------------------------------------|---------------------------------------|---------------------------------------|----------------------------------------|
| Installation          | Rien                                | Docker + pip                          | Docker + pip                          | Docker + pip                           |
| Ajouter un joueur     | `INSERT INTO players VALUES (?, ?)` | `INSERT INTO players VALUES (%s, %s)` | `INSERT INTO players VALUES (%s, %s)` | `insert_one({"name": n, "score": s})`  |
| Lire les joueurs      | `SELECT * FROM players`             | `SELECT * FROM players`               | `SELECT * FROM players`               | `find()`                               |
| Notions à comprendre  | SQL, `?`, `commit`                  | SQL, `%s`, `autocommit`               | SQL, `%s`, `cursor`, `USE`            | dictionnaire, collection               |
| Lignes de code        | 24                                  | 24                                    | 28                                    | 20                                     |
| Piège                 | Accepte des données fausses         | `%s` même pour un nombre              | Penser à créer la base                | Une faute de frappe crée un champ      |

Classement: Mongodb (1), Sqlite (2), Postgre (3), Mysql (4)

# Vitesse
Insertion de 5000 lignes dans les db.

|                                     | SQLite       | PostgreSQL   | MySQL           | MongoDB      |
|-------------------------------------|--------------|--------------|-----------------|--------------|
| Résultat essai 1           | 15 367 ms    | 4 061 ms     | 11 161 ms       | 996 ms       |
| Résultat essai 2           | 17 563 ms    | 18 600 ms    | 19 338 ms       | 992 ms       |
| Résultat essai 3           | 32 047 ms    | 5 685 ms     | 27 009 ms       | 904 ms       |
| Moyenne       | 3 ms         | 2,3 ms       | 24,3 ms         | 7,7 ms       |

Classement: Postgre (1), Sqlite (2), Mongodb (3), Mysql (4)

# Plusieurs utilisateurs
Insertion de requête à nombre variable. On regarde quand ils crachent (Unité, nb d'insertion / s)

|                   | SQLite                          | PostgreSQL   | MySQL        | MongoDB      |
|-------------------|---------------------------------|--------------|--------------|--------------|
| 1 utilisateur     | ~180                            | 155          | 322          | 2 353        |
| 10 utilisateurs   | ~180 (plante 1 fois sur 3)      | 5 344        | 1 089        | 4 820        |
| 50 utilisateurs   | Plante (`database is locked`)   | 10 188       | 2 448        | 5 371        |

Classement: Postgre (1), Mongodb (2), Mysql (3), Sqlite (4)

# Sécurité
Authentification, lors d'une insertion dans la db.

|                        | SQLite                  | PostgreSQL                        | MySQL   | MongoDB |
|------------------------|-------------------------|-----------------------------------|---------|---------|
| Bon mot de passe       | ENTRÉ                   | Non testé (le script teste Mongo) | ENTRÉ   | ENTRÉ   |
| Mauvais mot de passe   | Pas de mot de passe     | Non testé                         | REFUSÉ  | REFUSÉ  |
| Sans mot de passe      | ENTRÉ                   | Non testé                         | REFUSÉ  | ENTRÉ   |

Classement: Postgre (1), Mysql (1), Sqlite (3), Mongodb (4)

