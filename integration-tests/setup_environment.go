package integration_tests

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

// Environment — окружение для интеграционных тестов.
type Environment struct {
	ServerURL string
	DB        *sql.DB
}

// PrepareEnvironment — подключение к серверу (имя контейнера http в test-сети)
// и к БД (idempotent-загрузка seeds).
func PrepareEnvironment(t *testing.T) *Environment {
	env := &Environment{
		ServerURL: "http://http:8080",
		DB:        prepareDatabase(t),
	}
	return env
}

func prepareDatabase(t *testing.T) *sql.DB {
	// AllowNativePasswords=true: контейнер БД поднят с
	// --default-authentication-plugin=mysql_native_password, а литерал
	// mysql.Config{} по умолчанию запрещает native password, и FormatDSN
	// сериализует allowNativePasswords=false в DSN.
	cfg := mysql.Config{
		User:                 "root",
		Passwd:               "pass",
		Net:                  "tcp",
		Addr:                 "db:3306",
		DBName:               "books",
		AllowNativePasswords: true,
	}
	dsn := cfg.FormatDSN()

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("Failed to open database connection:", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatal("Failed to ping database:", err)
	}

	loadSeeds(t, db)
	return db
}

// loadSeeds — детерминированная загрузка seeds/books.sql:
// очищает таблицу (создаётся миграцией при старте http-контейнера) и
// вставляет канонический набор из 10 книг.
func loadSeeds(t *testing.T, db *sql.DB) {
	content, path, err := readSeedsFile()
	if err != nil {
		t.Skipf("seeds file not available, skipping seed loading: %v", err)
	}
	_ = path

	if _, err := db.Exec("delete from books"); err != nil {
		t.Fatal("Failed to clear books table (was it created by migration?):", err)
	}

	for _, stmt := range splitSQLStatements(string(content)) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal("Failed to execute seed statement:", err, "\nStatement:\n", stmt)
		}
	}
}

// readSeedsFile — ищет seeds/books.sql относительно CWD:
// в контейнере tester CWD=/app (mount /app/seeds), локально — каталог пакета
// (go test) или корень репозитория (CI).
func readSeedsFile() ([]byte, string, error) {
	candidates := []string{"seeds/books.sql", "../seeds/books.sql"}
	for _, path := range candidates {
		if content, err := os.ReadFile(path); err == nil {
			return content, path, nil
		}
	}
	return nil, "", os.ErrNotExist
}

func splitSQLStatements(sqlContent string) []string {
	return strings.Split(sqlContent, ";")
}
