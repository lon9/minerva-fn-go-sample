package fn

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
)

func init() {
	functions.HTTP("Hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from go")
	})
	functions.HTTP("Upper", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if !q.Has("msg") {
			http.Error(w, "missing query parameter: msg", http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, strings.ToUpper(q.Get("msg")))
	})
}
