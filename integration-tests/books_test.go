package integration_tests

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type envelope struct {
	Success bool            `json:"success"`
	Payload json.RawMessage `json:"payload"`
	Error   *string         `json:"error"`
}

type bookJson struct {
	ID     int64  `json:"id"`
	Author string `json:"author"`
	Book   string `json:"book"`
}

func getJSON(t *testing.T, url string) (int, envelope) {
	t.Helper()

	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body of GET %s: %v", url, err)
	}

	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("unmarshal envelope of GET %s: %v\nBody: %s", url, err, body)
	}

	return resp.StatusCode, env
}

func TestGetAllBooks(t *testing.T) {
	env := PrepareEnvironment(t)

	status, response := getJSON(t, env.ServerURL+"/")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, response.Success)
	assert.Nil(t, response.Error)

	var books []bookJson
	require.NoError(t, json.Unmarshal(response.Payload, &books))
	assert.Len(t, books, 10)
	assert.Equal(t, int64(1), books[0].ID)
	assert.Equal(t, "Robert C. Martin", books[0].Author)
	assert.Equal(t, "Clean Code", books[0].Book)
	assert.Equal(t, int64(10), books[9].ID)
}

func TestGetBookById(t *testing.T) {
	env := PrepareEnvironment(t)

	status, response := getJSON(t, env.ServerURL+"/id/3")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, response.Success)
	assert.Nil(t, response.Error)

	var book bookJson
	require.NoError(t, json.Unmarshal(response.Payload, &book))
	assert.Equal(t, bookJson{ID: 3, Author: "Eric Evans", Book: "Domain-Driven Design"}, book)
}

func TestGetBookByIdNotFound(t *testing.T) {
	env := PrepareEnvironment(t)

	status, response := getJSON(t, env.ServerURL+"/id/999")

	assert.Equal(t, http.StatusNotFound, status)
	assert.False(t, response.Success)
	assert.Equal(t, "null", string(response.Payload))
	assert.NotNil(t, response.Error)
	assert.Equal(t, "book not found: id=999", *response.Error)
}

func TestGetBookByIdInvalidId(t *testing.T) {
	env := PrepareEnvironment(t)

	status, response := getJSON(t, env.ServerURL+"/id/abc")

	assert.Equal(t, http.StatusBadRequest, status)
	assert.False(t, response.Success)
	assert.Equal(t, "null", string(response.Payload))
	assert.NotNil(t, response.Error)
	assert.Equal(t, "invalid id", *response.Error)
}
