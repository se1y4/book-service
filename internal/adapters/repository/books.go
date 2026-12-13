package repository

import (
	"context"

	"git.drom.ru/book-services/book-service/internal/domain/entity"
	"git.drom.ru/book-services/book-service/internal/infrastructure/database"
	"gorm.io/gorm"
)

// BooksRepository — доступ к таблице books через gorm.
type BooksRepository struct {
	db *gorm.DB
}

// NewBooksRepository — конструктор.
func NewBooksRepository(conn *database.Connection) *BooksRepository {
	return &BooksRepository{db: conn.Db}
}

// List — все записи.
func (r *BooksRepository) List(ctx context.Context) ([]entity.Book, error) {
	var books []entity.Book
	err := r.db.WithContext(ctx).Order("id").Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

// FindById — одна запись по id (gorm.ErrRecordNotFound, если нет).
func (r *BooksRepository) FindById(ctx context.Context, id int64) (*entity.Book, error) {
	var book entity.Book
	err := r.db.WithContext(ctx).First(&book, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}
