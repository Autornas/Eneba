// Package httpx holds HTTP helpers shared by all feature packages:
// JSON encoding, error mapping and middleware.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// Domain errors returned by services; WriteError maps them to status codes in one place.
var (
	ErrNotFound      = errors.New("not found")
	ErrBadRequest    = errors.New("bad request")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrConflict      = errors.New("conflict")
	ErrUnsupported   = errors.New("unsupported media type")
	ErrTooMany       = errors.New("too many requests")
	ErrUnprocessable = errors.New("unprocessable entity")
)

// clientError carries a message that is safe to show to the API client, plus the
// kind (ErrBadRequest, ErrNotFound, ...) that decides the status code.
type clientError struct {
	kind error
	msg  string
}

func (e *clientError) Error() string { return e.msg }
func (e *clientError) Unwrap() error { return e.kind }

// BadRequest returns a 400 error whose message is sent to the client as is.
func BadRequest(format string, args ...any) error {
	return &clientError{kind: ErrBadRequest, msg: fmt.Sprintf(format, args...)}
}

// NotFound returns a 404 error whose message is sent to the client as is.
func NotFound(format string, args ...any) error {
	return &clientError{kind: ErrNotFound, msg: fmt.Sprintf(format, args...)}
}

// Unauthorized returns a 401 error whose message is sent to the client as is.
func Unauthorized(msg string) error { return &clientError{kind: ErrUnauthorized, msg: msg} }

// Conflict returns a 409 error whose message is sent to the client as is.
func Conflict(msg string) error { return &clientError{kind: ErrConflict, msg: msg} }

// UnsupportedMediaType returns a 415 error whose message is sent to the client as is.
func UnsupportedMediaType(msg string) error { return &clientError{kind: ErrUnsupported, msg: msg} }

// Unprocessable returns a 422 error whose message is sent to the client as is.
func Unprocessable(msg string) error { return &clientError{kind: ErrUnprocessable, msg: msg} }

// TooManyRequests returns a 429 error whose message is sent to the client as is.
func TooManyRequests(msg string) error { return &clientError{kind: ErrTooMany, msg: msg} }

type errorBody struct {
	Error string `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // keep ">=" readable in error messages; this is JSON, not HTML
	if err := enc.Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

// ReadJSON decodes a size-limited JSON body and rejects unknown fields.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return BadRequest("invalid JSON body: %v", err)
	}
	return nil
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrBadRequest):
		status = http.StatusBadRequest
	case errors.Is(err, ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, ErrUnsupported):
		status = http.StatusUnsupportedMediaType
	case errors.Is(err, ErrTooMany):
		status = http.StatusTooManyRequests
	case errors.Is(err, ErrUnprocessable):
		status = http.StatusUnprocessableEntity
	}

	// Only messages built with the helpers above reach the client; anything else
	// (a pgx error, a wrapped sentinel) gets the generic status text, so internals
	// such as SQL never leak.
	msg := http.StatusText(status)
	var ce *clientError
	switch {
	case status == http.StatusInternalServerError:
		slog.Error("internal error", "err", err)
	case errors.As(err, &ce):
		msg = ce.msg
	}
	WriteJSON(w, status, errorBody{Error: msg})
}
