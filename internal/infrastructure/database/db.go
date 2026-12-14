package database

import (
	"database/sql"
	"time"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Connection struct {
	Db *gorm.DB
}

var connection = &Connection{Db: nil}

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

		if err := sqlDb.Ping(); err != nil {
			return nil, err
		}

		db, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDb}), &gorm.Config{
			PrepareStmt: true,
		})
		if err != nil {
			return nil, err
		}

		connection.Db = db
	}

	return connection, nil
}
