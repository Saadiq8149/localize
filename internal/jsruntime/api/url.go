package api

import (
	"encoding/json/v2"
	"fmt"
	"net/url"
	"strings"

	"github.com/fastschema/qjs"
)

type JsURL struct {
	Scheme   string `json:"scheme"`
	Host     string `json:"host"`
	Hostname string `json:"hostname"`
	Port     string `json:"port"`
	Path     string `json:"path"`
	RawQuery string `json:"rawQuery"`
	Fragment string `json:"fragment"`
}

func url_parse(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected url string")
	}

	uri, err := url.Parse(args[0].String())
	if err != nil {
		return nil, err
	}

	result := JsURL{
		Scheme:   uri.Scheme,
		Host:     uri.Host,
		Hostname: uri.Hostname(),
		Port:     uri.Port(),
		Path:     uri.Path,
		RawQuery: uri.RawQuery,
		Fragment: uri.Fragment,
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	return this.Context().ParseJSON(string(data)), nil
}

func url_parse_query(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected query string")
	}

	query := strings.TrimPrefix(args[0].String(), "?")

	values, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)

	for key := range values {
		result[key] = values.Get(key)
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	return this.Context().ParseJSON(string(data)), nil
}

func url_encode_query(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsObject() {
		return nil, fmt.Errorf("expected query object")
	}

	data, err := args[0].JSONStringify()
	if err != nil {
		return nil, err
	}

	params := make(map[string]string)

	if err := json.Unmarshal([]byte(data), &params); err != nil {
		return nil, err
	}

	values := url.Values{}

	for key, value := range params {
		values.Set(key, value)
	}

	return this.Context().NewString(values.Encode()), nil
}

func url_resolve(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 2 || !args[0].IsString() || !args[1].IsString() {
		return nil, fmt.Errorf("expected base and relative url strings")
	}

	base, err := url.Parse(args[0].String())
	if err != nil {
		return nil, err
	}

	relative, err := url.Parse(args[1].String())
	if err != nil {
		return nil, err
	}

	result := base.ResolveReference(relative)

	return this.Context().NewString(result.String()), nil
}

func url_module(ctx *qjs.Context) *qjs.Value {
	module := ctx.NewObject()

	module.SetPropertyStr("parse", ctx.Function(url_parse))
	module.SetPropertyStr("parseQuery", ctx.Function(url_parse_query))
	module.SetPropertyStr("encodeQuery", ctx.Function(url_encode_query))
	module.SetPropertyStr("resolve", ctx.Function(url_resolve))

	return module
}
