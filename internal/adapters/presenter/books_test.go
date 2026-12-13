package presenter

import (
	"encoding/json"
	"testing"

	"git.drom.ru/book-services/book-service/internal/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBooksPresenter_MakeListResponse(t *testing.T) {
	pres := NewBooksPresenter()
	books := []entity.Book{
		{ID: 1, Author: "Robert C. Martin", Book: "Clean Code"},
		{ID: 2, Author: "Andrew Hunt, David Thomas", Book: "The Pragmatic Programmer"},
	}

	payload, err := pres.MakeListResponse(books)
	require.NoError(t, err)

	var raw struct {
		Success bool            `json:"success"`
		Payload json.RawMessage `json:"payload"`
		Error   *string         `json:"error"`
	}
	require.NoError(t, json.Unmarshal(payload, &raw))
	assert.True(t, raw.Success)
	assert.Nil(t, raw.Error)

	var booksJson []map[string]interface{}
	require.NoError(t, json.Unmarshal(raw.Payload, &booksJson))
	assert.Len(t, booksJson, 2)
	assert.EqualValues(t, 1, booksJson[0]["id"])
	assert.Equal(t, "Robert C. Martin", booksJson[0]["author"])
	assert.Equal(t, "Clean Code", booksJson[0]["book"])
}

func TestBooksPresenter_MakeBookResponse(t *testing.T) {
	pres := NewBooksPresenter()
	book := &entity.Book{ID: 7, Author: "Fred Brooks", Book: "The Mythical Man-Month"}

	payload, err := pres.MakeBookResponse(book)
	require.NoError(t, err)

	var raw struct {
		Success bool            `json:"success"`
		Payload json.RawMessage `json:"payload"`
		Error   *string         `json:"error"`
	}
	require.NoError(t, json.Unmarshal(payload, &raw))
	assert.True(t, raw.Success)
	assert.Nil(t, raw.Error)

	var bookJson map[string]interface{}
	require.NoError(t, json.Unmarshal(raw.Payload, &bookJson))
	assert.EqualValues(t, 7, bookJson["id"])
	assert.Equal(t, "Fred Brooks", bookJson["author"])
	assert.Equal(t, "The Mythical Man-Month", bookJson["book"])
}

func TestBooksPresenter_MakeErrorEnvelope(t *testing.T) {
	pres := NewBooksPresenter()

	payload, err := pres.MakeErrorEnvelope("book not found: id=999")
	require.NoError(t, err)

	var raw struct {
		Success bool            `json:"success"`
		Payload json.RawMessage `json:"payload"`
		Error   *string         `json:"error"`
	}
	require.NoError(t, json.Unmarshal(payload, &raw))
	assert.False(t, raw.Success)
	assert.Equal(t, "null", string(raw.Payload))
	assert.NotNil(t, raw.Error)
	assert.Equal(t, "book not found: id=999", *raw.Error)
}
