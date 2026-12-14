# book-service

## API

Единый JSON-конверт во всех ответах:

```json
{ "success": true, "payload": [ ... ], "error": null }
```

| Метод | Путь | Описание |
|---|---|---|
| GET | `/` | Все книги (200, `payload` содержит массив из 10 `{id, author, book}`) |
| GET | `/id/{id}` | Книга по ID: 200 (одна запись), 404 (`error="book not found: id=<N>"`), 400 (`error="invalid id"`) |
| GET | `/health` | Healthcheck |
| GET | `/metrics` | Prometheus-метрики |

Документация API: `doc/swagger.yml` (OpenAPI 3.0.3). Go-клиент генерируется из неё
(`make client`, результат: `gen/book_client.gen.go`).

## Быстрый старт (локальная песочница)

Требуется Docker.

```sh
make up
make load_seeds
curl localhost:8085/
curl localhost:8085/id/3
curl localhost:8085/id/999
curl localhost:8085/id/abc
make down
```

Порты: `8085 → 8080` (API), `2345-2346 → 2345-2346` (Delve), `3306 → 3306` (MySQL).

## Основные команды

| Команда | Назначение |
|---|---|
| `make go` | запуск сервиса локально (`go run`, без Docker) |
| `make test` | fmt + vet + unit-тесты с coverage |
| `make lint` / `lint-all` / `lint-fix` | golangci-lint (MR-изменения / всё / с --fix) |
| `make migrate` / `migrate_down` / `migrate_up_1` / `migrate_down_1` | миграции через `migrate/migrate:v4.15.2` в Docker |
| `make migrate_create name=X` | скелет новой миграции |
| `make load_seeds` | загрузка `seeds/*.sql` |
| `make client` | генерация Go-клиента из `doc/swagger.yml` (oapi-codegen) |
| `make up-integration-tests-environment` / `down-...` | test-стек (`docker-compose.test.yml`) |
| `make run-integration-tests` | прогон интеграционных тестов в контейнере `tester` |

## Дебаг (Delve в Docker)

Схема: wiki.farpost.net, страница 522019034 («Дебаг в докере»); в сервисе
реализована штатно:

**1. Сервис (dev-контейнер).** `make up`: сервис стартует через `air`, а `full_bin`
в `build/air.toml` запускает бинарник под отладчиком:

```sh
dlv --headless --listen=:2345 --accept-multiclient --continue --api-version=2 exec ./tmp/main
```

Delve слушает `:2345` внутри контейнера, compose публикует `127.0.0.1:2345`.
В GoLand: **Run → Edit Configurations → + → Go Remote → `localhost:2345`**.
Ставите брейкпоинты, запускаете конфигурацию: процесс уже запущен с `--continue`,
брейкпоинты достигаются живым запросом. `--accept-multiclient` позволяет
пере-аттачиться после hot-reload (изменение `.go`-файла → air пересобирает и
перезапускает процесс под dlv).

Альтернативный режим `build/go_debug.sh`: запуск конкретного бинарника под dlv
на порту `2346` (`dlv --headless --listen=:2346 --api-version=2 exec "$@"`).

**2. Интеграционные тесты.** `make up-integration-tests-environment` поднимает
test-стек, контейнер `tester` работает демоном:
`dlv test ./integration-tests/... --listen=:2345 --headless=true --api-version=2`.
GoLand: **Go Remote → `localhost:2345`**. `make run-integration-tests`: прогон
тестов; брейкпоинты достигаются в GoLand.

## Структура

```
cmd/book-service/
cmd/seeds/
internal/
  domain/
  adapters/
  fxcontainer/
  infrastructure/
build/
configs/
deployments/
doc/swagger.yml
gen/
migrations/
seeds/
integration-tests/
```
