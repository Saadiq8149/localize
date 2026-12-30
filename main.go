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
		panic("error loading .env")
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

	testAddon, err := addonManager.GetAddon("test")
	if err == nil {
		jsRuntime.LoadAddon(testAddon)
		jsRuntime.GetAddonManifest(testAddon.Id)
	}

	if err := stremio.StartAddonServer(); err != nil {
		panic("error starting server")
	}
}
