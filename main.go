package main

import (
	"localize/internal/addon"
	"localize/internal/stremio"

	"github.com/joho/godotenv"
)

func main() {
	// dev
	if err := godotenv.Load(); err != nil {
		panic("error loading .env")
	}
	// dev

	addonManager, err := addon.NewAddonManager()
	if err != nil {
		panic(err)
	}
	addonManager.GetAddon("a")

	if err := stremio.StartAddonServer(); err != nil {
		panic("error starting server")
	}
}
