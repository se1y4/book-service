FROM harbor.drom.ru/proxy_cache/library/golang:1.25-alpine as builder
ENV GO111MODULE=on
ENV GOPRIVATE=git.drom.ru
RUN mkdir /user && \
    echo 'nobody:x:65534:65534:nobody:/:' > /user/passwd && \
    echo 'nobody:x:65534:' > /user/group
RUN apk update && apk add --no-cache git tzdata ca-certificates
RUN go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.15.2
RUN mkdir /build
WORKDIR /build
COPY ./go.mod ./
COPY ./go.sum ./
RUN go mod download
COPY ./cmd ./cmd
COPY ./internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o book-service ./cmd/book-service/main.go

FROM harbor.drom.ru/proxy_cache/library/alpine:3.15
LABEL author=book-service
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /user/group /user/passwd /etc/
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /build/book-service /
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
RUN cp /usr/share/zoneinfo/Asia/Vladivostok /etc/localtime

COPY ./migrations ./migrations
COPY ./build/docker-entrypoint.sh /usr/local/bin/docker-entrypoint
COPY ./build/docker-entrypoint-ci.sh /usr/local/bin/docker-entrypoint-ci
RUN chmod +x /usr/local/bin/docker-entrypoint
RUN chmod +x /usr/local/bin/docker-entrypoint-ci

WORKDIR /

EXPOSE 8080

USER nobody:nobody
CMD ["docker-entrypoint", "./book-service"]
