package dto

import (
	"errors"
	"fmt"
)

// Ошибки фичи «books».
var (
	// ErrInvalidID — id в запросе не является целым положительным числом.
	ErrInvalidID = errors.New("invalid id")
	// ErrInternal — непредвиденная внутренняя ошибка.
	ErrInternal = errors.New("internal error")
)

// ErrBookNotFound — книга с таким id не найдена.
func ErrBookNotFound(id int64) error {
	return fmt.Errorf("book not found: id=%d", id)
}
