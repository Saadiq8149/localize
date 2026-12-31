package main

import (
	"localize/internal/api"

	"github.com/joho/godotenv"
)

func main() {
	// dev
	if err := godotenv.Load(); err != nil {
		panic("error loading .env " + err.Error())
	}
	// dev

	registryServer := api.NewRegistryServer()
	if err := registryServer.Start(); err != nil {
		panic("error starting server " + err.Error())
	}
}
