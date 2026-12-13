SHELL := /bin/bash
GO := docker run --rm -it -v $(PWD):/usr/src/myapp -v $(GOPATH):/go -w /usr/src/myapp -p 8080:8080 harbor.drom.ru/proxy_cache/library/golang:1.25-alpine go
DATABASE := 'mysql://root:pass@tcp(db:3306)/books'
OAPI_CODEGEN_VERSION ?= v2.4.1
.PHONY: test
test:
	go fmt ./...
	go vet ./...
	@echo "--> Testing..."
	go test --count=1 -coverprofile=coverage.out ./internal/... ; cat coverage.out | awk 'BEGIN {cov=0; stat=0;} $$3!="" { cov+=($$3==1?$$2:0); stat+=$$2; } END {printf("Total coverage: %.2f%% of statements\n", (cov/stat)*100);}'
	go test --count=1 -coverprofile=coverage.out ./cmd/... ; cat coverage.out | awk 'BEGIN {cov=0; stat=0;} $$3!="" { cov+=($$3==1?$$2:0); stat+=$$2; } END {printf("Total coverage: %.2f%% of statements\n", (cov/stat)*100);}'

.PHONY: lint
lint:
	@# инструкция по установке https://golangci-lint.run/welcome/install/
	@# линтит только последние изменение (флаг -n)
	golangci-lint run -c .golangci.yml -n ./cmd/... ./internal/...

.PHONY: lint-all
lint-all:
	@# инструкция по установке https://golangci-lint.run/welcome/install/
	golangci-lint run -c .golangci.yml  ./cmd/... ./internal/...

.PHONY: lint-fix
lint-fix:
	@# инструкция по установке https://golangci-lint.run/welcome/install/
	golangci-lint run -c .golangci.yml --fix -n ./cmd/... ./internal/...

.PHONY: govuln
govuln:
	hash govulncheck 2>/dev/null || { echo >&2 "PLEASE INSTALL: go install golang.org/x/vuln/cmd/govulncheck@latest"; exit 1; }
	@echo "--> Finding vulnerabilities..."
	govulncheck ./...

.PHONY: golist
golist:
	@echo "--> Finding modules updates..."
	go list -u -mod=readonly -f '{{if (and (not (or .Main .Indirect)) .Update)}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' -m all

.PHONY: up
up:
	@echo "--> Create network"
	- docker network create book_service 2>/dev/null
	@echo "--> Docker Compose Up..."
	docker-compose -f deployments/docker-compose.yml up -d --build

.PHONY: down
down:
	@echo "--> Docker Compose Down..."
	docker-compose -f deployments/docker-compose.yml down
	- docker network rm book_service

.PHONY: restart
restart: down up

.PHONY: go
go:
	go fmt ./...
	go vet ./...
	@echo "--> Service running..."
	go run cmd/book-service/main.go

.PHONY: migrate
migrate:
	docker run --rm -v $(PWD)/migrations:/migrations --network book_service migrate/migrate:v4.15.2 \
		-path=/migrations/ -database $(DATABASE) up

.PHONY: migrate_down
migrate_down:
	docker run --rm -v $(PWD)/migrations:/migrations --network book_service migrate/migrate:v4.15.2 \
		-path=/migrations/ -database $(DATABASE) down -all

.PHONY: migrate_down_1
migrate_down_1:
	# откатить текущую миграцию
	docker run --rm -v $(PWD)/migrations:/migrations --network book_service migrate/migrate:v4.15.2 \
		-path=/migrations/ -database $(DATABASE) down 1

.PHONY: migrate_up_1
migrate_up_1:
	# накатить следующую миграцию
	docker run --rm -v $(PWD)/migrations:/migrations --network book_service migrate/migrate:v4.15.2 \
		-path=/migrations/ -database $(DATABASE) up 1

.PHONY: migrate_create
migrate_create:
	docker run --rm -v $(PWD)/migrations:/migrations migrate/migrate:v4.15.2 create -ext sql -dir /migrations -seq $(name)

.PHONY: load_seeds
load_seeds:
	go run -mod=readonly cmd/seeds/main.go

.PHONY: client
client:
	@echo "--> Generating Go client from doc/swagger.yml..."
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) \
		-config=configs/oapi-codegen.yaml doc/swagger.yml

.PHONY: format
format:
	go fmt ./...

.PHONY: up-integration-tests-environment
up-integration-tests-environment:
	docker-compose -f deployments/docker-compose.test.yml up -d

.PHONY: down-integration-tests-environment
down-integration-tests-environment:
	docker-compose -f deployments/docker-compose.test.yml down --remove-orphans

.PHONY: check-server
check-server:
	@echo "--> Ожидание запуска сервера"
	@start_time=$$(date +%s); \
	while ! docker-compose -f deployments/docker-compose.test.yml exec tester nc -z http 8080; do \
		current_time=$$(date +%s); \
		elapsed_time=$$(( current_time - start_time )); \
		if [ "$$elapsed_time" -ge 60 ]; then \
			echo "Ошибка: ожидание сервера превысило 1 минуту."; \
			exit 1; \
		fi; \
		sleep 1; \
		echo "Waiting for server..."; \
	done

.PHONY: run-integration-tests
run-integration-tests: up-integration-tests-environment check-server
	- docker-compose -f deployments/docker-compose.test.yml exec tester go test -count=1 -v ./integration-tests/...
