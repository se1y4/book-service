FROM harbor.drom.ru/proxy_cache/library/golang:1.25-alpine as builder
# Force the go compiler to use modules
ENV GO111MODULE=on
ENV GOPRIVATE=git.drom.ru
# Create the user and group files to run unprivileged
RUN mkdir /user && \
    echo 'nobody:x:65534:65534:nobody:/:' > /user/passwd && \
    echo 'nobody:x:65534:' > /user/group
RUN apk update && apk add --no-cache git tzdata ca-certificates
RUN go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.15.2
RUN go install github.com/air-verse/air@v1.61.1
RUN mkdir /build
WORKDIR /build
# Import the code
COPY ./go.mod ./
COPY ./go.sum ./
RUN go mod download
COPY ./cmd ./cmd
COPY ./internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go install github.com/go-delve/delve/cmd/dlv@latest
RUN cp /usr/share/zoneinfo/Asia/Vladivostok /etc/localtime
COPY ./build/go_debug.sh /usr/local/bin/go_debug.sh
COPY ./build/dev-entrypoint.sh /usr/local/bin/dev-entrypoint
RUN chmod +x /usr/local/bin/dev-entrypoint

ENV GOCACHE=$HOME/build/.cache/go-build

WORKDIR /build

# dev-entrypoint накатывает миграции (если BOOK_SERVICE_DEV_MODE != false),
# затем запускает air: `air -c ./build/air.toml` (см. build/air.toml).
ENTRYPOINT ["dev-entrypoint"]

CMD ["-c", "./build/air.toml"]

EXPOSE 8080
