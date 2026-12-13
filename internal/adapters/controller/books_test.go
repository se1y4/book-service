package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/domain/entity"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// fakeListBooks — заглушка интерактора «все книги».
type fakeListBooks struct {
	books []entity.Book
	err   error
}

func (f fakeListBooks) ListBooks() ([]entity.Book, error) {
	return f.books, f.err
}

// fakeGetBookById — заглушка интерактора «книга по id».
type fakeGetBookById struct {
	book *entity.Book
	err  error
}

func (f fakeGetBookById) GetBookById(id int64) (*entity.Book, error) {
	return f.book, f.err
}

func newTestController(listBooks ListBooksService, getBookById GetBookByIdService) *BooksController {
	logger, _ := test.NewNullLogger()
	return NewBooksController(listBooks, getBookById, presenterForTest{}, logger)
}

// presenterForTest — настоящая презентация для юнит-тестов контроллера.
type presenterForTest struct{}

func (presenterForTest) MakeListResponse(books []entity.Book) ([]byte, error) {
	payload := dto.ToBookDtoList(books)
	return json.Marshal(dto.Envelope{Success: true, Payload: payload})
}

func (presenterForTest) MakeBookResponse(book *entity.Book) ([]byte, error) {
	payload := dto.ToBookDto(*book)
	return json.Marshal(dto.Envelope{Success: true, Payload: payload})
}

func (presenterForTest) MakeErrorEnvelope(message string) ([]byte, error) {
	return json.Marshal(dto.Envelope{Success: false, Error: &message})
}

// newTestRouter — роутер с реальными маршрутами фичи «books».
func newTestRouter(ctrl *BooksController) *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/", ctrl.List).Methods(http.MethodGet)
	router.HandleFunc("/id/{id}", ctrl.GetByID).Methods(http.MethodGet)
	return router
}

// serve — обработка GET-запроса через тестовый роутер.
func serve(t *testing.T, ctrl *BooksController, path string) *httptest.ResponseRecorder {
	t.Helper()
	router := newTestRouter(ctrl)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func readBody(t *testing.T, rec *httptest.ResponseRecorder) []byte {
	t.Helper()
	body, err := io.ReadAll(rec.Body)
	require.NoError(t, err)
	return body
}

func decodeEnvelope(t *testing.T, body []byte) *dto.Envelope {
	t.Helper()
	var envelope struct {
		Success bool            `json:"success"`
		Payload json.RawMessage `json:"payload"`
		Error   *string         `json:"error"`
	}
	require.NoError(t, json.Unmarshal(body, &envelope))
	return &dto.Envelope{Success: envelope.Success, Error: envelope.Error}
}

func TestBooksController_List_Happy(t *testing.T) {
	books := make([]entity.Book, 10)
	for i := range books {
		books[i] = entity.Book{ID: int64(i + 1), Author: "author", Book: "book"}
	}
	ctrl := newTestController(fakeListBooks{books: books}, nil)

	rec := serve(t, ctrl, "/")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	body := readBody(t, rec)
	envelope := decodeEnvelope(t, body)
	assert.True(t, envelope.Success)
	assert.Nil(t, envelope.Error)

	// payload — массив из 10 записей {id, author, book}
	var listResponse struct {
		Payload []dto.BookDto `json:"payload"`
	}
	require.NoError(t, json.Unmarshal(body, &listResponse))
	assert.Len(t, listResponse.Payload, 10)
	assert.Equal(t, int64(1), listResponse.Payload[0].ID)
	assert.Equal(t, "author", listResponse.Payload[0].Author)
	assert.Equal(t, "book", listResponse.Payload[0].Book)
}

func TestBooksController_List_InternalError(t *testing.T) {
	ctrl := newTestController(fakeListBooks{err: gorm.ErrInvalidDB}, nil)

	rec := serve(t, ctrl, "/")

	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	body := readBody(t, rec)
	envelope := decodeEnvelope(t, body)
	assert.False(t, envelope.Success)
	assert.NotNil(t, envelope.Error)
	assert.Equal(t, "internal error", *envelope.Error)
}

func TestBooksController_GetByID_Happy(t *testing.T) {
	book := entity.Book{ID: 3, Author: "Eric Evans", Book: "Domain-Driven Design"}
	ctrl := newTestController(nil, fakeGetBookById{book: &book})

	rec := serve(t, ctrl, "/id/3")

	assert.Equal(t, http.StatusOK, rec.Code)

	body := readBody(t, rec)
	envelope := decodeEnvelope(t, body)
	assert.True(t, envelope.Success)
	assert.Nil(t, envelope.Error)

	var bookResponse struct {
		Payload dto.BookDto `json:"payload"`
	}
	require.NoError(t, json.Unmarshal(body, &bookResponse))
	assert.Equal(t, dto.BookDto{ID: 3, Author: "Eric Evans", Book: "Domain-Driven Design"}, bookResponse.Payload)
}

func TestBooksController_GetByID_NotFound(t *testing.T) {
	ctrl := newTestController(nil, fakeGetBookById{err: gorm.ErrRecordNotFound})

	rec := serve(t, ctrl, "/id/999")

	assert.Equal(t, http.StatusNotFound, rec.Code)

	body := readBody(t, rec)
	envelope := decodeEnvelope(t, body)
	assert.False(t, envelope.Success)
	assert.NotNil(t, envelope.Error)
	assert.Equal(t, "book not found: id=999", *envelope.Error)
}

func TestBooksController_GetByID_InternalError(t *testing.T) {
	ctrl := newTestController(nil, fakeGetBookById{err: gorm.ErrInvalidDB})

	rec := serve(t, ctrl, "/id/3")

	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	body := readBody(t, rec)
	envelope := decodeEnvelope(t, body)
	assert.False(t, envelope.Success)
	assert.Equal(t, "internal error", *envelope.Error)
}

func TestBooksController_GetByID_InvalidId(t *testing.T) {
	ctrl := newTestController(nil, fakeGetBookById{})

	for _, id := range []string{"abc", "1.5", "-4", "0"} {
		rec := serve(t, ctrl, "/id/"+id)

		assert.Equal(t, http.StatusBadRequest, rec.Code, "id=%s", id)

		body := readBody(t, rec)
		envelope := decodeEnvelope(t, body)
		assert.False(t, envelope.Success)
		assert.NotNil(t, envelope.Error)
		assert.Equal(t, "invalid id", *envelope.Error)
	}
}
