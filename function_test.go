package fn

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPing2(t *testing.T) {
	w := httptest.NewRecorder()
	ping2(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if got, want := w.Body.String(), "pong2\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestPing2ContentType(t *testing.T) {
	w := httptest.NewRecorder()
	ping2(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if got, want := w.Result().Header.Get("Content-Type"), "text/plain"; !strings.HasPrefix(got, want) {
		t.Errorf("Content-Type = %q, want prefix %q", got, want)
	}
}
