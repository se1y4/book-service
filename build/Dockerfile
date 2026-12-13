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
RUN mkdir /build
WORKDIR /build
# Import the code
COPY ./go.mod ./
COPY ./go.sum ./
RUN go mod download
COPY ./cmd ./cmd
COPY ./internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o book-service ./cmd/book-service/main.go

FROM harbor.drom.ru/proxy_cache/library/alpine:3.15
LABEL author=book-service
# Import the time zone files
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
# Import the user and group files
COPY --from=builder /user/group /user/passwd /etc/
# Import the CA certs
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Import the compiled go executable
COPY --from=builder /build/book-service /
# Import the migrate binary (used by docker-entrypoint.sh)
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
RUN cp /usr/share/zoneinfo/Asia/Vladivostok /etc/localtime

COPY ./migrations ./migrations
COPY ./build/docker-entrypoint.sh /usr/local/bin/docker-entrypoint
COPY ./build/docker-entrypoint-ci.sh /usr/local/bin/docker-entrypoint-ci
RUN chmod +x /usr/local/bin/docker-entrypoint
RUN chmod +x /usr/local/bin/docker-entrypoint-ci

WORKDIR /

EXPOSE 8080

# Run as unprivileged
USER nobody:nobody
CMD ["docker-entrypoint", "./book-service"]
