package dto

import "git.drom.ru/book-services/book-service/internal/domain/entity"

type BookDto struct {
	ID     int64  `json:"id"`
	Author string `json:"author"`
	Book   string `json:"book"`
}

type Envelope struct {
	Success bool        `json:"success"`
	Payload interface{} `json:"payload"`
	Error   *string     `json:"error"`
}

func ToBookDto(book entity.Book) BookDto {
	return BookDto{
		ID:     book.ID,
		Author: book.Author,
		Book:   book.Book,
	}
}

func ToBookDtoList(books []entity.Book) []BookDto {
	result := make([]BookDto, 0, len(books))
	for _, book := range books {
		result = append(result, ToBookDto(book))
	}
	return result
}
