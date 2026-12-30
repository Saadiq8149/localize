package jsruntime

import (
	"fmt"
	"localize/internal/addon"
	"os"

	"github.com/fastschema/qjs"
)

type JsRuntime struct {
	runtime        *qjs.Runtime
	addon          *qjs.Value
	currentAddonId string
}

func NewJsRuntime() (*JsRuntime, error) {
	rt, err := qjs.New(qjs.Option{
		DisableFilesystem: true,
		MemoryLimit:       32 * 1024 * 1024,
		MaxExecutionTime:  10_000,
	})
	if err != nil {
		return nil, err
	}

	return &JsRuntime{
		runtime: rt,
	}, nil
}

func (rt *JsRuntime) Close() {
	if rt.addon != nil {
		rt.addon.Free()
	}

	rt.runtime.Close()
}

func (rt *JsRuntime) LoadAddon(addon *addon.Addon) error {
	if rt.addon != nil && rt.currentAddonId == addon.Id {
		return nil
	}

	code, err := os.ReadFile(addon.JsFile)
	if err != nil {
		return err
	}

	addonObject, err := rt.runtime.Eval(
		addon.JsFile,
		qjs.Code(string(code)),
		qjs.TypeModule(),
	)
	if err != nil {
		return err
	}

	if rt.addon != nil {
		rt.addon.Free()
	}

	rt.addon = addonObject
	rt.currentAddonId = addon.Id

	return nil
}

func (rt *JsRuntime) GetAddonManifest(addonId string) error {
	if addonId != rt.currentAddonId || rt.addon == nil {
		return fmt.Errorf("addon not loaded")
	}

	manifestObject := rt.addon.GetPropertyStr("manifest")
	defer manifestObject.Free()

	manifestJson, err := manifestObject.JSONStringify()
	if err != nil {
		return err
	}

	fmt.Println(manifestJson)

	return nil
}
