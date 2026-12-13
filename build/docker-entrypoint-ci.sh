#!/bin/sh
set -e

start_time=$(date +%s)

while : ; do
  current_time=$(date +%s)
  elapsed_time=$(( current_time - start_time ))

  if [ -f "$CI_PROJECT_DIR/configs/.env.ci" ]; then
    echo 'Файл найден!'
    break
  elif [ "$elapsed_time" -ge 30 ]; then
    echo "Ошибка: ожидание файла превысило 30 секунд."
    exit 1
  fi

  sleep 1
done

set -a
. "$CI_PROJECT_DIR/configs/.env.ci"
set +a

echo 'Ожидание запуска базы данных'

start_time=$(date +%s)
while ! nc -z db 3306; do
  current_time=$(date +%s)
  elapsed_time=$(( current_time - start_time ))

  if [ "$elapsed_time" -ge 60 ]; then
    echo "Ошибка: ожидание базы данных превысило 1 минуту."
    exit 1
  fi

  sleep 1
  echo "Waiting for database..."
done

echo 'База данных запущена!'

exec "$1"
