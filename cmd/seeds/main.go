package main

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"git.drom.ru/book-services/book-service/internal/infrastructure/conf"
	"git.drom.ru/book-services/book-service/internal/infrastructure/database"
	"gorm.io/gorm"
)

func main() {
	config, err := conf.NewConf()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	conn, err := database.GetConnection(config.Db)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Выполнить все сиды из папки
	runSQLSeeds(conn.Db, "seeds")
}

func runSQLSeeds(db *gorm.DB, dirPath string) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatalf("Failed to read seed directory: %v", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		fullPath := filepath.Join(dirPath, entry.Name())

		content, err := os.ReadFile(fullPath)
		if err != nil {
			log.Fatalf("Failed to read SQL file %s: %v", fullPath, err)
		}

		log.Printf("Executing seed: %s", entry.Name())

		// Разбиваем на отдельные запросы
		statements := splitSQLStatements(string(content))

		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if err := db.Exec(stmt).Error; err != nil {
				log.Printf("Failed to execute SQL in %s: %v\nStatement:\n%s", fullPath, err, stmt)
			}
		}
	}

	log.Println("All SQL seeds executed successfully.")
}

func splitSQLStatements(sql string) []string {
	// Простой сплит по ; (можно улучшить для edge-cases)
	return strings.Split(sql, ";")
}
