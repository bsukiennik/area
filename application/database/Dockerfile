FROM postgres:16-alpine

# Scripts are executed on the first start of a fresh database volume
COPY init/*.sql /docker-entrypoint-initdb.d/
