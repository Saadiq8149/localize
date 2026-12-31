package api

import "github.com/fastschema/qjs"

func LoadApi(rt *qjs.Runtime) {
	ctx := rt.Context()

	localize := ctx.NewObject()

	localize.SetPropertyStr("http", http_module(ctx))
	localize.SetPropertyStr("url", url_module(ctx))
	localize.SetPropertyStr("crypto", crypto_module(ctx))
	localize.SetPropertyStr("html", html_module(ctx))
	localize.SetPropertyStr("log", ctx.Function(log))

	ctx.Global().SetPropertyStr("localize", localize)
}
