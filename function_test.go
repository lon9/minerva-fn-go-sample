package fn

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEcho(t *testing.T) {
	tests := []struct {
		target string
		status int
		body   string
	}{
		{"/?msg=hi", http.StatusOK, "hi\n"},
		{"/?msg=a+b%26c", http.StatusOK, "a b&c\n"},
		{"/?msg=%3Chtml%3E", http.StatusOK, "<html>\n"},
		{"/?msg=", http.StatusOK, "\n"},
		{"/", http.StatusBadRequest, "missing query parameter: msg\n"},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		echo(w, httptest.NewRequest(http.MethodGet, tt.target, nil))
		if w.Code != tt.status || w.Body.String() != tt.body {
			t.Errorf("%s: got %d %q, want %d %q", tt.target, w.Code, w.Body.String(), tt.status, tt.body)
		}
		if got := w.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("%s: Content-Type = %q", tt.target, got)
		}
	}
}
