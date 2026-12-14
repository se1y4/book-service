package integration_tests

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

type Environment struct {
	ServerURL string
	DB        *sql.DB
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func PrepareEnvironment(t *testing.T) *Environment {
	env := &Environment{
		ServerURL: envOr("INTEGRATION_TESTS_SERVER_URL", "http://http:8080"),
		DB:        prepareDatabase(t),
	}
	return env
}

func prepareDatabase(t *testing.T) *sql.DB {
	dbHost := envOr("INTEGRATION_TESTS_DB_HOST", "db")
	dbConnString := fmt.Sprintf("root:pass@tcp(%s:3306)/books", dbHost)
	db, err := sql.Open("mysql", dbConnString)
	if err != nil {
		t.Fatal("Failed to open database connection:", err)
	}

	if _, err := db.Exec("DROP DATABASE IF EXISTS books"); err != nil {
		t.Fatal("failed to drop database:", err)
	}

	if _, err := db.Exec("CREATE DATABASE books"); err != nil {
		t.Fatal("failed to create database:", err)
	}

	if _, err := db.Exec("USE books"); err != nil {
		t.Fatal("failed to select database:", err)
	}

	migrateDBConnString := fmt.Sprintf("mysql://root:pass@tcp(%s:3306)/books", dbHost)
	err = executeCommand("migrate", "-path", "../migrations", "-database", migrateDBConnString, "up")
	if err != nil {
		t.Fatal("failed to execute migrations:", err)
	}

	loadSeeds(t, db)
	return db
}

func loadSeeds(t *testing.T, db *sql.DB) {
	content, err := readSeedsFile()
	if err != nil {
		t.Fatal("seeds file not available:", err)
	}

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

func readSeedsFile() ([]byte, error) {
	for _, path := range []string{"../seeds/books.sql", "seeds/books.sql"} {
		if content, err := os.ReadFile(path); err == nil {
			return content, nil
		}
	}
	return nil, os.ErrNotExist
}

func splitSQLStatements(sqlContent string) []string {
	return strings.Split(sqlContent, ";")
}

func executeCommand(name string, arg ...string) error {
	cmd := exec.Command(name, arg...)

	var stderr, stdout bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stdout

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("ошибка при выполнении команды '%s %s': %s, stderr: %s, stdout: %s",
			name, arg, err, stderr.String(), stdout.String())
	}

	return nil
}
