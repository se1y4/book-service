#!/bin/sh
set -e

HOST="${BOOK_SERVICE_DB_HOST}"
PORT="${BOOK_SERVICE_DB_PORT}"
DATABASE="mysql://${BOOK_SERVICE_DB_USER}:${BOOK_SERVICE_DB_PASSWORD}@tcp(${HOST}:${PORT})/${BOOK_SERVICE_DB_NAME}"

start_time=$(date +%s)
while ! nc -z "$HOST" "$PORT"; do
  current_time=$(date +%s)
  elapsed_time=$(( current_time - start_time ))

  if [ "$elapsed_time" -ge 60 ]; then
    echo "Ошибка: ожидание базы данных превысило 1 минуту."
    exit 1
  fi

  sleep 1
  echo "Waiting for database..."
done

if [ "$BOOK_SERVICE_DEV_MODE" != 'false' ]; then
  migrate -path=/migrations/ -database $DATABASE up
fi;

exec "$1"
