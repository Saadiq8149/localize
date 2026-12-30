package stremio

import (
	"cmp"
	"fmt"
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

// stremio addon handlers
func (s *StremioServer) manifestHandler(w http.ResponseWriter, r *http.Request) {
	addonId := r.PathValue("addonId")
	if err := s.loadAddon(addonId); err != nil {
		http.Error(w, "invalid addon id: "+err.Error(), 404)
		return
	}

	manifest, err := s.jsRuntime.GetAddonManifest(addonId)
	if err != nil {
		http.Error(w, "error fetching manifest: "+err.Error(), 500)
		return
	}
	w.Write([]byte(manifest))
}
func (s *StremioServer) catalogHandler(w http.ResponseWriter, r *http.Request) {
	addonId := r.PathValue("addonId")
	if err := s.loadAddon(addonId); err != nil {
		http.Error(w, "invalid addon id: "+err.Error(), 404)
		return
	}

	mediaType := r.PathValue("type")
	id := r.PathValue("id")
	extra := r.PathValue("extra")

	catalog, err := s.jsRuntime.GetAddonCatalog(addonId, mediaType, id, extra)
	if err != nil {
		http.Error(w, "error fetching catalog: "+err.Error(), 500)
		return
	}
	w.Write([]byte(catalog))
}
func (s *StremioServer) metaHandler(w http.ResponseWriter, r *http.Request) {
	addonId := r.PathValue("addonId")
	if err := s.loadAddon(addonId); err != nil {
		http.Error(w, "invalid addon id: "+err.Error(), 404)
		return
	}

	mediaType := r.PathValue("type")
	id := r.PathValue("id")

	meta, err := s.jsRuntime.GetAddonMeta(addonId, mediaType, id)
	if err != nil {
		http.Error(w, "error fetching meta: "+err.Error(), 500)
		return
	}
	w.Write([]byte(meta))
}
func (s *StremioServer) streamHandler(w http.ResponseWriter, r *http.Request) {
	addonId := r.PathValue("addonId")
	if err := s.loadAddon(addonId); err != nil {
		http.Error(w, "invalid addon id: "+err.Error(), 404)
		return
	}

	mediaType := r.PathValue("type")
	id := r.PathValue("id")

	streams, err := s.jsRuntime.GetAddonStreams(addonId, mediaType, id)
	if err != nil {
		http.Error(w, "error fetching streams: "+err.Error(), 500)
		return
	}
	w.Write([]byte(streams))
}

// TODO FUTURE (︶︹︶)
// subtitle, addonCatalog, player, library handlers

func (s *StremioServer) StartAddonServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/{addonId}/manifest.json", s.manifestHandler)
	mux.HandleFunc("/{addonId}/catalog/{type}/{id}", s.catalogHandler)
	mux.HandleFunc("/{addonId}/catalog/{type}/{id}/{extra}", s.catalogHandler)
	mux.HandleFunc("/{addonId}/meta/{type}/{id}", s.metaHandler)
	mux.HandleFunc("/{addonId}/stream/{type}/{id}", s.streamHandler)

	port := cmp.Or(os.Getenv("PORT"), "8000")
	fmt.Println("starting server on :" + port)

	if err := http.ListenAndServe(":"+port, stremioMiddleware(mux)); err != nil {
		return err
	}
	return nil
}
