#!/bin/sh
set -e

DATABASE="mysql://${BOOK_SERVICE_DB_USER}:${BOOK_SERVICE_DB_PASSWORD}@tcp(${BOOK_SERVICE_DB_HOST}:${BOOK_SERVICE_DB_PORT})/${BOOK_SERVICE_DB_NAME}"

if [ "$BOOK_SERVICE_DEV_MODE" != 'false' ]; then
  migrate -path=/build/migrations/ -database "$DATABASE" up
fi

exec air "$@"
