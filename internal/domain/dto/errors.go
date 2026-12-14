package dto

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidID = errors.New("invalid id")
	ErrInternal  = errors.New("internal error")
)

func ErrBookNotFound(id int64) error {
	return fmt.Errorf("book not found: id=%d", id)
}
