package interactor

import (
	"context"

	"git.drom.ru/book-services/book-service/internal/domain/entity"
)

type BooksRepository interface {
	List(ctx context.Context) ([]entity.Book, error)
	FindById(ctx context.Context, id int64) (*entity.Book, error)
}

type ListBooksInteractor struct {
	repo BooksRepository
}

func NewListBooksInteractor(repo BooksRepository) *ListBooksInteractor {
	return &ListBooksInteractor{repo: repo}
}

func (i *ListBooksInteractor) ListBooks() ([]entity.Book, error) {
	return i.repo.List(context.Background())
}

type GetBookByIdInteractor struct {
	repo BooksRepository
}

func NewGetBookByIdInteractor(repo BooksRepository) *GetBookByIdInteractor {
	return &GetBookByIdInteractor{repo: repo}
}

func (i *GetBookByIdInteractor) GetBookById(id int64) (*entity.Book, error) {
	return i.repo.FindById(context.Background(), id)
}
