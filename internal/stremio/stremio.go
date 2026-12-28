package stremio

import (
	"cmp"
	"fmt"
	"net/http"
	"os"
)

func testHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("test http handler response"))
}

func StartAddonServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/test", testHandler)

	port := cmp.Or(os.Getenv("PORT"), "8000")
	fmt.Println("starting server on :" + port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		return err
	}
	return nil
}
