# AREA database POC

This folder is dedicated to the POC of the AREA project database.

It tests multiple databases, including:
- SQLite
- PostgreSQL
- MySQL
- MongoDB

Four python scripts in each database folder test:
- The migration of the schema, by adding new fields to a table
- The backup and the restore of the data
- The execution time of the queries

A docker compose is set in each folder to test how easy it is to launch the database.

## How to test

First, install the python drivers:

```bash
./setup.sh
```

Then, start the databases and run all the tests at once:

```bash
./run_all.sh
```

Or, to test a single database, go in its folder and type (for postgresql,
mysql and mongodb, start the container first with the docker compose):

```bash
docker compose -f <db>/docker-compose.yml up -d --wait
.venv/bin/python <db>/init.py --reset
.venv/bin/python <db>/migrate.py
.venv/bin/python <db>/backup.py
.venv/bin/python <db>/benchmark.py --rows 2000 --repeats 3
```

Use Ctrl+C to shutdown the scripts, and for the server databases:

```bash
docker compose -f <db>/docker-compose.yml down -v
```

## Criterias

- How easy it is to install and launch the database with docker
- How easy it is to add new fields to an existing table
- How reliable the backup and the restore of the data are
- The execution time of the queries

## The descision

### SQLite:
SQLite is the easiest to set up: it is a file, with no docker, no server and no credentials. Adding fields and backing up are pure python, and the migration is idempotent. It is also the fastest on the queries, with a lookup by id around 0.016 ms.

It cannot be reached over the network, so the backend and the other services cannot share it.

### PostgreSQL:
PostgreSQL starts with a single `docker compose up -d --wait`: the server is healthy and the data lives in a named volume. The migration is the shared `03_migration.sql`; adding `created_at` and `is_active` is a single `ALTER TABLE`, and re-running it does nothing. The backup uses `pg_dump`, restores into a scratch database with `pg_restore` and checks the row counts.

Queries are fast (0.12 ms by id, 0.11 ms by email after indexing) and the SQLAlchemy integration is straightforward. PostgreSQL is also the database already used by the backend POC.

### MySQL:
MySQL also starts with one docker compose command, but the container needs a little more configuration (root password, database to create). The migration is the same SQL file and works as well; the backup uses `mysqldump` and restores into a scratch database without losing rows.

Queries are slower than PostgreSQL (0.42 ms by id, 2.2 ms for a filtered scan), mostly because of the driver and the network round trips. SQLAlchemy stays easy to use: only the URL and the driver change.

### MongoDB:
MongoDB is just as easy to launch with docker compose, with a healthcheck and a named volume. Since it is schemaless, there is no table to alter: the migration is an `update_many` with `$set`, short but written by hand.

The backup uses `mongodump` and `mongorestore` with `--nsFrom` and `--nsTo` to restore into another database, the fiddliest command of the four. Queries are the slowest (1 ms by id), and its ORM, MongoEngine or PyMongo, is a separate model from the SQL ones.

---

**Based on these criterias, we decided to use PostgreSQL for the AREA database.**
