package fn

import (
	"net/http"
	"net/http/httptest"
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

func TestVersion(t *testing.T) {
	w := httptest.NewRecorder()
	version(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if got, want := w.Body.String(), "v1\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}
