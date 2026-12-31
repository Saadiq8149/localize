package stremio

import (
	"cmp"
	"localize/internal/addon"
	"localize/internal/jsruntime"
	"net/http"
	"os"
	"strings"
)

type StremioServer struct {
	jsRuntime    *jsruntime.JsRuntime
	addonManager *addon.AddonManager
}

func NewStremioServer(jsRuntime *jsruntime.JsRuntime, addonManager *addon.AddonManager) *StremioServer {
	return &StremioServer{
		jsRuntime:    jsRuntime,
		addonManager: addonManager,
	}
}

func stremioMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.TrimSuffix(r.URL.Path, ".json")
		r.URL.RawPath = strings.TrimSuffix(r.URL.RawPath, ".json")

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		// TODO caching
		// w.Header().Set("Cache-Control", "max-age=3600")

		next.ServeHTTP(w, r)
	})
}

func (s *StremioServer) loadAddon(addonId string) error {
	addon, err := s.addonManager.GetAddon(addonId)
	if err != nil {
		return err
	}
	return s.jsRuntime.LoadAddon(addon)
}

func (s *StremioServer) StartAddonServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{addonId}/manifest", s.manifestHandler)
	mux.HandleFunc("GET /{addonId}/catalog/{type}/{id}", s.catalogHandler)
	mux.HandleFunc("GET /{addonId}/catalog/{type}/{id}/{extra}", s.catalogHandler)
	mux.HandleFunc("GET /{addonId}/meta/{type}/{id}", s.metaHandler)
	mux.HandleFunc("GET /{addonId}/stream/{type}/{id}", s.streamHandler)

	port := cmp.Or(os.Getenv("PORT"), "8000")

	if err := http.ListenAndServe("127.0.0.1:"+port, stremioMiddleware(mux)); err != nil {
		return err
	}
	return nil
}
