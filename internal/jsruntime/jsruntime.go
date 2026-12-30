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
		addon.Id+".js",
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

func (rt *JsRuntime) GetAddonManifest(addonId string) (string, error) {
	if addonId != rt.currentAddonId || rt.addon == nil {
		return "", fmt.Errorf("addon not loaded")
	}

	manifestObject := rt.addon.GetPropertyStr("manifest")
	defer manifestObject.Free()

	manifestJson, err := manifestObject.JSONStringify()
	if err != nil {
		return "", err
	}
	return manifestJson, nil
}

func (rt *JsRuntime) GetAddonCatalog(addonId string, mediaType string, id string, extra string) (string, error) {
	if addonId != rt.currentAddonId || rt.addon == nil {
		return "", fmt.Errorf("addon not loaded")
	}

	catalog, err := rt.addon.Invoke("catalog", mediaType, id, extra)
	if err != nil {
		return "", err
	}
	defer catalog.Free()

	if catalog.IsPromise() {
		resolved, err := catalog.Await()
		if err != nil {
			return "", err
		}
		defer resolved.Free()

		catalog = resolved
	}

	catalogJson, err := catalog.JSONStringify()
	if err != nil {
		return "", err
	}
	return catalogJson, nil
}

func (rt *JsRuntime) GetAddonMeta(addonId string, mediaType string, id string) (string, error) {
	if addonId != rt.currentAddonId || rt.addon == nil {
		return "", fmt.Errorf("addon not loaded")
	}

	meta, err := rt.addon.Invoke("meta", mediaType, id)
	if err != nil {
		return "", err
	}
	defer meta.Free()

	if meta.IsPromise() {
		resolved, err := meta.Await()
		if err != nil {
			return "", err
		}
		defer resolved.Free()

		meta = resolved
	}

	metaJson, err := meta.JSONStringify()
	if err != nil {
		return "", err
	}
	return metaJson, nil
}

func (rt *JsRuntime) GetAddonStreams(addonId string, mediaType string, id string) (string, error) {
	if addonId != rt.currentAddonId || rt.addon == nil {
		return "", fmt.Errorf("addon not loaded")
	}

	stream, err := rt.addon.Invoke("stream", mediaType, id)
	if err != nil {
		return "", err
	}
	defer stream.Free()

	if stream.IsPromise() {
		resolved, err := stream.Await()
		if err != nil {
			return "", err
		}
		defer resolved.Free()

		stream = resolved
	}

	streamJson, err := stream.JSONStringify()
	if err != nil {
		return "", err
	}
	return streamJson, nil
}
