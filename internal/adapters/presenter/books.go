package presenter

import (
	"encoding/json"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/domain/entity"
)

type BooksPresenter struct{}

func NewBooksPresenter() *BooksPresenter {
	return &BooksPresenter{}
}

func (p *BooksPresenter) MakeListResponse(books []entity.Book) ([]byte, error) {
	payload := dto.ToBookDtoList(books)
	return json.Marshal(dto.Envelope{
		Success: true,
		Payload: payload,
	})
}

func (p *BooksPresenter) MakeBookResponse(book *entity.Book) ([]byte, error) {
	payload := dto.ToBookDto(*book)
	return json.Marshal(dto.Envelope{
		Success: true,
		Payload: payload,
	})
}

func (p *BooksPresenter) MakeErrorEnvelope(message string) ([]byte, error) {
	return json.Marshal(dto.Envelope{
		Success: false,
		Error:   &message,
	})
}
