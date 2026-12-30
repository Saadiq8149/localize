package addon

import (
	"context"
	"encoding/json"
	"fmt"
)

type Request struct {
	Resource string
	Id       string
	Extra    map[string]string
}

type Addon interface {
	Call(ctx context.Context, req Request) (json.RawMessage, error)
}

type AddonManager struct {
	addons map[string]Addon
}

func NewAddonManager() AddonManager {
	addons := make(map[string]Addon)
	return AddonManager{
		addons: addons,
	}
}

func (a *AddonManager) GetAddon(id string) (Addon, error) {
	addon, exists := a.addons[id]
	if !exists {
		return nil, fmt.Errorf("invalid addon id")
	}
	return addon, nil
}

func (a *AddonManager) RegisterAddon(id string, addon Addon) error {
	_, exists := a.addons[id]
	if !exists {
		return fmt.Errorf("already exists")
	}
	a.addons[id] = addon
	return nil
}

func (a *AddonManager) CallAddon(ctx context.Context, id string, req Request) (json.RawMessage, error) {
	addon, err := a.GetAddon(id)
	if err != nil {
		return nil, err
	}
	return addon.Call(ctx, req)
}
