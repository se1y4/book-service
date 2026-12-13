package interactor

import (
	"context"

	"git.drom.ru/book-services/book-service/internal/domain/entity"
)

// BooksRepository — контракт доступа к таблице books.
type BooksRepository interface {
	List(ctx context.Context) ([]entity.Book, error)
	FindById(ctx context.Context, id int64) (*entity.Book, error)
}

// ListBooksInteractor — бизнес-логика «все книги».
type ListBooksInteractor struct {
	repo BooksRepository
}

// NewListBooksInteractor — конструктор.
func NewListBooksInteractor(repo BooksRepository) *ListBooksInteractor {
	return &ListBooksInteractor{repo: repo}
}

// ListBooks — возвращает все книги.
func (i *ListBooksInteractor) ListBooks() ([]entity.Book, error) {
	return i.repo.List(context.Background())
}

// GetBookByIdInteractor — бизнес-логика «книга по id».
type GetBookByIdInteractor struct {
	repo BooksRepository
}

// NewGetBookByIdInteractor — конструктор.
func NewGetBookByIdInteractor(repo BooksRepository) *GetBookByIdInteractor {
	return &GetBookByIdInteractor{repo: repo}
}

// GetBookById — возвращает книгу по id
// (или gorm.ErrRecordNotFound, если запись отсутствует).
func (i *GetBookByIdInteractor) GetBookById(id int64) (*entity.Book, error) {
	return i.repo.FindById(context.Background(), id)
}
