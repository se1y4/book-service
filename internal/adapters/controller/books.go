package controller

import (
	"errors"
	"net/http"
	"strconv"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/domain/entity"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// ListBooksService — контракт интерактора «все книги» (для контроллера).
type ListBooksService interface {
	ListBooks() ([]entity.Book, error)
}

// GetBookByIdService — контракт интерактора «книга по id» (для контроллера).
type GetBookByIdService interface {
	GetBookById(id int64) (*entity.Book, error)
}

// BooksPresenter — контракт презентации (для контроллера).
type BooksPresenter interface {
	MakeListResponse(books []entity.Book) ([]byte, error)
	MakeBookResponse(book *entity.Book) ([]byte, error)
	MakeErrorEnvelope(message string) ([]byte, error)
}

// BooksController — HTTP-хендлеры фичи «books».
type BooksController struct {
	listBooks   ListBooksService
	getBookById GetBookByIdService
	presenter   BooksPresenter
	logger      *logrus.Logger
}

// NewBooksController — конструктор.
func NewBooksController(
	listBooks ListBooksService,
	getBookById GetBookByIdService,
	presenter BooksPresenter,
	logger *logrus.Logger,
) *BooksController {
	return &BooksController{
		listBooks:   listBooks,
		getBookById: getBookById,
		presenter:   presenter,
		logger:      logger,
	}
}

// List — GET / — все записи.
func (c *BooksController) List(w http.ResponseWriter, r *http.Request) {
	books, err := c.listBooks.ListBooks()
	if err != nil {
		c.logger.Errorf("list books: %v", err)
		c.writeError(w, http.StatusInternalServerError, dto.ErrInternal.Error())
		return
	}

	payload, err := c.presenter.MakeListResponse(books)
	if err != nil {
		c.writeRawError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

// GetByID — GET /id/{id} — запись по ID.
func (c *BooksController) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(mux.Vars(r)["id"])
	if err != nil {
		c.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	book, err := c.getBookById.GetBookById(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.writeError(w, http.StatusNotFound, dto.ErrBookNotFound(id).Error())
			return
		}
		c.logger.Errorf("get book by id=%d: %v", id, err)
		c.writeError(w, http.StatusInternalServerError, dto.ErrInternal.Error())
		return
	}

	payload, err := c.presenter.MakeBookResponse(book)
	if err != nil {
		c.writeRawError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

// parseID — разбор path-параметра id в целое положительное число.
func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, dto.ErrInvalidID
	}
	return id, nil
}

// writeJSON — отправка JSON-ответа с кодом статуса.
func writeJSON(w http.ResponseWriter, status int, payload []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// payload — JSON, сгенерированный презентатором, не данные запроса.
	_, _ = w.Write(payload) //nolint:gosec // G705 — ответ не содержит данных клиента
}

// writeError — JSON-конверт с ошибкой и кодом статуса.
func (c *BooksController) writeError(w http.ResponseWriter, status int, message string) {
	payload, err := c.presenter.MakeErrorEnvelope(message)
	if err != nil {
		c.writeRawError(w, err)
		return
	}
	writeJSON(w, status, payload)
}

// writeRawError — fallback на http.Error, если конверт не собрался.
func (c *BooksController) writeRawError(w http.ResponseWriter, err error) {
	c.logger.Errorf("marshal error envelope: %v", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
