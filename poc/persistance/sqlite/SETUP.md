# SQLite setup (no Docker needed)

SQLite is embedded in Python's standard library: there is no daemon, port or
credentials. The database is just a file at `data/poc.sqlite3`.

```bash
python3 sqlite/init.py --reset      # create tables + seed
python3 sqlite/migrate.py           # add created_at / is_active
python3 sqlite/backup.py            # dump + restore into data/sqlite_restore.sqlite3
python3 sqlite/benchmark.py --rows 2000 --repeats 3
```

Optional container run (useless in practice, included only to test Docker here):

```bash
docker compose -f sqlite/docker-compose.yml run --rm sqlite
```

It mounts the repo at `/poc` and runs the benchmark with the file-backed DB.
Verdict: Docker adds nothing for SQLite - the host commands are simpler.
