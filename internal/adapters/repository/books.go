package repository

import (
	"context"

	"git.drom.ru/book-services/book-service/internal/domain/entity"
	"git.drom.ru/book-services/book-service/internal/infrastructure/database"
	"gorm.io/gorm"
)

type BooksRepository struct {
	db *gorm.DB
}

func NewBooksRepository(conn *database.Connection) *BooksRepository {
	return &BooksRepository{db: conn.Db}
}

func (r *BooksRepository) List(ctx context.Context) ([]entity.Book, error) {
	var books []entity.Book
	err := r.db.WithContext(ctx).Order("id").Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

func (r *BooksRepository) FindById(ctx context.Context, id int64) (*entity.Book, error) {
	var book entity.Book
	err := r.db.WithContext(ctx).First(&book, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}
