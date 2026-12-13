package database

import (
	"database/sql"
	"time"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"github.com/jmoiron/sqlx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Connection — пул соединений к MySQL: gorm + sqlx поверх одного *sql.DB.
type Connection struct {
	Db  *gorm.DB
	Dbx *sqlx.DB
}

var connection = &Connection{Db: nil, Dbx: nil}

// GetConnection — ленивое создание подключения (singleton).
func GetConnection(config dto.Db) (*Connection, error) {
	if connection.Db == nil {
		dsn := config.User + ":" + config.Password +
			"@tcp(" + config.Host + ":" + config.Port + ")/" +
			config.DbName + "?charset=" + config.Charset + "&parseTime=true"
		sqlDb, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}

		sqlDb.SetMaxOpenConns(config.MaxOpenConnections)
		sqlDb.SetMaxIdleConns(config.MaxIdleConnections)
		sqlDb.SetConnMaxLifetime(time.Duration(config.ConnMaxLifetime) * time.Second)

		db, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDb}), &gorm.Config{
			PrepareStmt: true,
		})
		if err != nil {
			return nil, err
		}

		dbx := sqlx.NewDb(sqlDb, "mysql")
		if err := dbx.Ping(); err != nil {
			return nil, err
		}

		connection.Db = db
		connection.Dbx = dbx
	}

	return connection, nil
}
