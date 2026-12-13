package presenter

import (
	"encoding/json"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/domain/entity"
)

// BooksPresenter — сборка JSON-конверта ответов фичи «books».
type BooksPresenter struct{}

// NewBooksPresenter — конструктор.
func NewBooksPresenter() *BooksPresenter {
	return &BooksPresenter{}
}

// MakeListResponse — конверт со списком книг (успешный путь).
func (p *BooksPresenter) MakeListResponse(books []entity.Book) ([]byte, error) {
	payload := dto.ToBookDtoList(books)
	return json.Marshal(dto.Envelope{
		Success: true,
		Payload: payload,
	})
}

// MakeBookResponse — конверт с одной книгой (успешный путь).
func (p *BooksPresenter) MakeBookResponse(book *entity.Book) ([]byte, error) {
	payload := dto.ToBookDto(*book)
	return json.Marshal(dto.Envelope{
		Success: true,
		Payload: payload,
	})
}

// MakeErrorEnvelope — конверт с ошибкой: success=false, payload=null, error=сообщение.
func (p *BooksPresenter) MakeErrorEnvelope(message string) ([]byte, error) {
	return json.Marshal(dto.Envelope{
		Success: false,
		Error:   &message,
	})
}
