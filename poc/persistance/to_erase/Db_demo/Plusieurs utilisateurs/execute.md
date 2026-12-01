# sqlite
python3 user_sqlite.py

# postgree
docker run -d --name pg -p 5432:5432 -e POSTGRES_PASSWORD=1234 postgres
pip install "psycopg[binary]"
python3 user_postgree.py

# mysql
docker run -d --name my -p 3306:3306 -e MYSQL_ROOT_PASSWORD=1234 mysql
pip install mysql-connector-python
python3 user_mysql.py

# mongodb
docker run -d --name mongo -p 27017:27017 mongo
pip install pymongo
python3 user_mango.py