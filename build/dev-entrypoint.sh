#!/bin/sh
set -e

# Dev-песочница: до запуска приложения (air) накатываем миграции,
# если включён dev-режим. Код смонтирован в /build, поэтому каталог
# миграций — /build/migrations.

DATABASE="mysql://${BOOK_SERVICE_DB_USER}:${BOOK_SERVICE_DB_PASSWORD}@tcp(${BOOK_SERVICE_DB_HOST}:${BOOK_SERVICE_DB_PORT})/${BOOK_SERVICE_DB_NAME}"

if [ "$BOOK_SERVICE_DEV_MODE" != 'false' ]; then
  migrate -path=/build/migrations/ -database "$DATABASE" up
fi

exec air "$@"
