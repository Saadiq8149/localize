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

func addStremioRoute(route string, mux *http.ServeMux, f http.HandlerFunc) {
	mux.HandleFunc(route, stremioMiddleware(f))
}

func stremioMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// TODO caching
		// w.Header().Set("Cache-Control", "max-age=3600")
		next.ServeHTTP(w, r)
	}
}

// stremio addon handlers
func manifestHandler(w http.ResponseWriter, r *http.Request) {
}
func catalogHandler(w http.ResponseWriter, r *http.Request) {
}
func metaHandler(w http.ResponseWriter, r *http.Request) {
}
func streamHandler(w http.ResponseWriter, r *http.Request) {
}

// TODO FUTURE (︶︹︶)
// subtitle, addonCatalog, player, library handlers

func StartAddonServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/test", testHandler)

	addStremioRoute(
		"/{id}/manifest.json",
		mux, manifestHandler,
	)
	addStremioRoute(
		"/{id}/catalog/{type}/{id}/{extra}.json",
		mux, catalogHandler,
	)
	addStremioRoute(
		"/{id}/meta/{type}/{id}.json",
		mux, metaHandler,
	)
	addStremioRoute(
		"/{id}/stream/{type}/{id}.json",
		mux, streamHandler,
	)

	port := cmp.Or(os.Getenv("PORT"), "8000")
	fmt.Println("starting server on :" + port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		return err
	}
	return nil
}
