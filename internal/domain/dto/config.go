package dto

import "github.com/sirupsen/logrus"

// Config — конфигурация сервиса, заполняется из ENV (префикс BOOK_SERVICE_).
type Config struct {
	DevMode      bool         `envconfig:"BOOK_SERVICE_DEV_MODE" default:"true"`
	Env          string       `envconfig:"BOOK_SERVICE_ENV" default:""`
	LogLevel     logrus.Level `envconfig:"BOOK_SERVICE_LOG_LEVEL" default:"info"`
	TimeZone     string       `envconfig:"BOOK_SERVICE_TIMEZONE" default:"Asia/Vladivostok"`
	HTTPServer   HTTPServer   `envconfig:"-"`
	Db           Db           `envconfig:"-"`
	CorsSettings CorsSettings `envconfig:"-"`
}

// HTTPServer — настройки HTTP-сервера.
type HTTPServer struct {
	HTTPIp              string `envconfig:"BOOK_SERVICE_HTTP_IP" default:"0.0.0.0"`
	HTTPPort            string `envconfig:"BOOK_SERVICE_HTTP_PORT" default:":8080"`
	HTTPReadTimeOut     int    `envconfig:"BOOK_SERVICE_HTTP_READ_TIMEOUT" default:"10"`
	HTTPWriteTimeOut    int    `envconfig:"BOOK_SERVICE_HTTP_WRITE_TIMEOUT" default:"11"`
	HTTPShutDownTimeOut int    `envconfig:"BOOK_SERVICE_HTTP_SHUTDOWN_TIMEOUT" default:"10"`
}

// Db — настройки подключения к MySQL.
type Db struct {
	Host               string `envconfig:"BOOK_SERVICE_DB_HOST" default:"localhost"`
	Port               string `envconfig:"BOOK_SERVICE_DB_PORT" default:"3306"`
	User               string `envconfig:"BOOK_SERVICE_DB_USER" default:"root"`
	Password           string `envconfig:"BOOK_SERVICE_DB_PASSWORD" default:"pass"`
	Charset            string `envconfig:"BOOK_SERVICE_DB_CHARSET" default:"utf8mb4"`
	DbName             string `envconfig:"BOOK_SERVICE_DB_NAME" default:"books"`
	MaxOpenConnections int    `envconfig:"BOOK_SERVICE_DB_MAX_OPEN_CONNECTIONS" default:"25"`
	MaxIdleConnections int    `envconfig:"BOOK_SERVICE_DB_MAX_IDLE_CONNECTIONS" default:"5"`
	ConnMaxLifetime    int    `envconfig:"BOOK_SERVICE_DB_CONN_MAX_LIFETIME" default:"60"` // в секундах
}

// CorsSettings — настройки CORS-заголовков.
type CorsSettings struct {
	CorsOrigin      string `envconfig:"BOOK_SERVICE_CORS_ORIGIN" default:"*"`
	CorsMaxAge      string `envconfig:"BOOK_SERVICE_CORS_MAX_AGE" default:"86400"`
	CorsMethods     string `envconfig:"BOOK_SERVICE_CORS_METHODS" default:"GET, POST, PUT, DELETE, PATCH, HEAD, OPTIONS"`
	CorsHeaders     string `envconfig:"BOOK_SERVICE_CORS_HEADERS" default:"Content-Type, Access-Control-Allow-Headers, Authorization"`
	CorsCredentials string `envconfig:"BOOK_SERVICE_CORS_CREDENTIALS" default:"true"`
}
