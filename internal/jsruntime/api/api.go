package api

import "github.com/fastschema/qjs"

func LoadApi(rt *qjs.Runtime) {
	ctx := rt.Context()

	localize := ctx.NewObject()

	localize.SetPropertyStr("url", url_module(ctx))
	localize.SetPropertyStr("http_request", ctx.Function(http_request))
	localize.SetPropertyStr("log", ctx.Function(log))

	ctx.Global().SetPropertyStr("localize", localize)
}
