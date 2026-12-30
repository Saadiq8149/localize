package main

import (
	"localize/internal/stremio"

	"github.com/joho/godotenv"
)

func main() {
	// dev
	if err := godotenv.Load(); err != nil {
		panic("error loading .env")
	}

	if err := stremio.StartAddonServer(); err != nil {
		panic("error starting server")
	}
}
