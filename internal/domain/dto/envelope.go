package dto

import "git.drom.ru/book-services/book-service/internal/domain/entity"

// BookDto — запись книги в JSON-ответе.
type BookDto struct {
	ID     int64  `json:"id"`
	Author string `json:"author"`
	Book   string `json:"book"`
}

// Envelope — единый JSON-конверт ответов сервиса:
// {"success": bool, "payload": ..., "error": string|null}.
type Envelope struct {
	Success bool        `json:"success"`
	Payload interface{} `json:"payload"`
	Error   *string     `json:"error"`
}

// ToBookDto — mapping сущности в DTO.
func ToBookDto(book entity.Book) BookDto {
	return BookDto{
		ID:     book.ID,
		Author: book.Author,
		Book:   book.Book,
	}
}

// ToBookDtoList — mapping списка сущностей в список DTO.
func ToBookDtoList(books []entity.Book) []BookDto {
	result := make([]BookDto, 0, len(books))
	for _, book := range books {
		result = append(result, ToBookDto(book))
	}
	return result
}
