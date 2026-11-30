package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	cases := []struct {
		err        error
		wantStatus int
		wantMsg    string
	}{
		{BadRequest("page must be >= 1, got %d", 0), 400, "page must be >= 1, got 0"},
		{fmt.Errorf("list: %w", BadRequest("bad sort")), 400, "bad sort"},
		{NotFound("product %q not found", "x"), 404, `product "x" not found`},
		{ErrConflict, 409, "Conflict"},                                            // bare sentinel: generic text
		{errors.New("pq: relation does not exist"), 500, "Internal Server Error"}, // never leaks
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		WriteError(rec, tc.err)
		var body struct{ Error string }
		_ = json.NewDecoder(rec.Body).Decode(&body)
		if rec.Code != tc.wantStatus || body.Error != tc.wantMsg {
			t.Errorf("%v: got %d %q, want %d %q", tc.err, rec.Code, body.Error, tc.wantStatus, tc.wantMsg)
		}
	}
}
