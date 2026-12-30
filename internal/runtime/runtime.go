package runtime

import (
	"github.com/fastschema/qjs"
)

type JsRuntime struct {
	// later maybe we can make it export addon1, addon2 and all instead so that we
	// can have all values loaded at once for speed addon{id}
	runtime        *qjs.Runtime
	qjsLoadedValue *qjs.Value
	currentAddonId string
}

func NewJsRuntime() JsRuntime {
	rt, _ := qjs.New(
		qjs.Option{
			DisableFilesystem: true,
			MemoryLimit:       32 * 1024 * 1024,
			MaxExecutionTime:  10_000,
		},
	)

	return JsRuntime{
		runtime: rt,
	}
}

func (rt *JsRuntime) Close() {
	rt.runtime.Close()
}

func (rt *JsRuntime) LoadAddon(addonId string) error {
	// fetch addonJsFile actually later
	if rt.currentAddonId == addonId {
		return nil
	}

	addonJsFilePath := ""
	addon, err := rt.runtime.Eval(addonJsFilePath, qjs.TypeModule())
	if err != nil {
		return err
	}

	rt.qjsLoadedValue = addon
	rt.currentAddonId = addonId
	return nil
}
