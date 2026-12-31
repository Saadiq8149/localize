package registry

import (
	"cmp"
	"net/http"
	"os"
	"time"
)

type RegistryServer struct {
	client *http.Client
}

func NewRegistryServer() *RegistryServer {
	return &RegistryServer{
		client: &http.Client{
			Timeout: time.Second * 5,
		},
	}
}

func (s *RegistryServer) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /addons", addonRegistryHandler)
	mux.HandleFunc("GET /addons/{id}", addonHandler)
	mux.HandleFunc("GET /addons/{id}/download", addonDownloadHandler)
	mux.HandleFunc("POST /addons", addonPublishHandler)
	mux.HandleFunc("DELETE /addons/{id}", addonDeleteHandler)

	port := cmp.Or(os.Getenv("PORT"), "8000")

	return http.ListenAndServe(":"+port, mux)
}
