package addon

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type AddonManager struct {
	addons map[string]Addon
}

func NewAddonManager() (*AddonManager, error) {
	addons := make(map[string]Addon)

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	addonsDir := filepath.Join(homeDir, ".localize", "addons")

	os.MkdirAll(addonsDir, 0755)
	entries, err := os.ReadDir(addonsDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		addonId := entry.Name()
		addons[addonId] = Addon{
			Id:     addonId,
			JsFile: filepath.Join(addonsDir, addonId, "addon.js"),
		}
	}

	return &AddonManager{
		addons: addons,
	}, nil
}

func (a *AddonManager) GetAddon(id string) (*Addon, error) {
	addon, exists := a.addons[id]
	if !exists {
		return nil, fmt.Errorf("invalid addon id")
	}
	return &addon, nil
}

func (a *AddonManager) CallAddon(ctx context.Context, id string, req Request) (json.RawMessage, error) {
	addon, err := a.GetAddon(id)
	if err != nil {
		return nil, err
	}
	return addon.Call(ctx, req)
}
