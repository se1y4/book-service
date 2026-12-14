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

type ListBooksService interface {
	ListBooks() ([]entity.Book, error)
}

type GetBookByIdService interface {
	GetBookById(id int64) (*entity.Book, error)
}

type BooksPresenter interface {
	MakeListResponse(books []entity.Book) ([]byte, error)
	MakeBookResponse(book *entity.Book) ([]byte, error)
	MakeErrorEnvelope(message string) ([]byte, error)
}

type BooksController struct {
	listBooks   ListBooksService
	getBookById GetBookByIdService
	presenter   BooksPresenter
	logger      *logrus.Logger
}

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

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, dto.ErrInvalidID
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, payload []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(payload) //nolint:gosec
}

func (c *BooksController) writeError(w http.ResponseWriter, status int, message string) {
	payload, err := c.presenter.MakeErrorEnvelope(message)
	if err != nil {
		c.writeRawError(w, err)
		return
	}
	writeJSON(w, status, payload)
}

func (c *BooksController) writeRawError(w http.ResponseWriter, err error) {
	c.logger.Errorf("marshal error envelope: %v", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
