package stremio

import "net/http"

// TODO FUTURE (︶︹︶)
// subtitle, addonCatalog, player, library handlers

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

	catalog, err := s.jsRuntime.CallFunction(addonId, "catalog", mediaType, id, extra)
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

	meta, err := s.jsRuntime.CallFunction(addonId, "meta", mediaType, id)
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

	streams, err := s.jsRuntime.CallFunction(addonId, "stream", mediaType, id)
	if err != nil {
		http.Error(w, "error fetching streams: "+err.Error(), 500)
		return
	}
	w.Write([]byte(streams))
}
