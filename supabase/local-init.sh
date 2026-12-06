#!/bin/sh
# Postgres only runs top-level files in /docker-entrypoint-initdb.d, so apply the
# migrations folder in order here. zz_seed.sql runs after this script.
set -e
for f in /docker-entrypoint-initdb.d/migrations/*.sql; do
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f "$f"
done
