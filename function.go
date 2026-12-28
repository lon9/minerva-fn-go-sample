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
	functions.HTTP("Ping2", ping2)
	functions.HTTP("Version", version)
}

// ping2 is named, unlike the Hello handler, so that the test can call it.
func ping2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong2")
}

func version(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "v1")
}
