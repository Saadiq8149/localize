package api

import "github.com/fastschema/qjs"

func LoadApi(rt *qjs.Runtime) {
	ctx := rt.Context()

	localize := ctx.NewObject()
	localize.SetPropertyStr("log", ctx.Function(log))

	ctx.Global().SetPropertyStr("localize", localize)
}
