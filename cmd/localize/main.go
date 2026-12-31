package main

import (
	"localize/internal/addon"
	"localize/internal/jsruntime"
	"localize/internal/stremio"

	"github.com/joho/godotenv"
)

func main() {
	// dev
	if err := godotenv.Load(); err != nil {
		panic("error loading .env " + err.Error())
	}
	// dev

	jsRuntime, err := jsruntime.NewJsRuntime()
	if err != nil {
		panic(err)
	}
	defer jsRuntime.Close()

	addonManager, err := addon.NewAddonManager()
	if err != nil {
		panic(err)
	}

	stremioServer := stremio.NewStremioServer(jsRuntime, addonManager)
	if err := stremioServer.StartAddonServer(); err != nil {
		panic("error starting server " + err.Error())
	}
}
