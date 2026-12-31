package api

import "github.com/fastschema/qjs"

func LoadApi(rt *qjs.Runtime) {
	ctx := rt.Context()

	localize := ctx.NewObject()
	localize.SetPropertyStr("log", ctx.Function(log))
	localize.SetPropertyStr("http_request", ctx.Function(http_request))

	ctx.Global().SetPropertyStr("localize", localize)
}
