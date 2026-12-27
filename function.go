package fn

import (
	"fmt"
	"net/http"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
)

func init() {
	functions.HTTP("Hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from go")
	})
	functions.HTTP("Echo", echo)
}

// echo writes the msg query parameter followed by a newline.
// It responds with 400 if msg is missing.
func echo(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if !query.Has("msg") {
		http.Error(w, "missing query parameter: msg", http.StatusBadRequest)
		return
	}
	// Without an explicit type, HTML in msg would be sniffed and rendered.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, query.Get("msg"))
}
