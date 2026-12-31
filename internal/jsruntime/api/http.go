package api

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fastschema/qjs"
)

const maxResponseSize = 4 * 1024 * 1024

var httpClient = &http.Client{
	Timeout: 8 * time.Second,
}

type JsHttpRequest struct {
	Method  string            `json:"method"`
	Body    string            `json:"body"`
	Headers map[string]string `json:"headers"`
}

type JsHttpResponse struct {
	Status  int         `json:"status"`
	Headers http.Header `json:"headers"`
	Body    string      `json:"body"`
	URL     string      `json:"url"`
}

func request(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected url string")
	}

	uriString := args[0].String()

	options := JsHttpRequest{
		Method: "GET",
	}

	if len(args) > 1 && !args[1].IsUndefined() {
		if !args[1].IsObject() {
			return nil, fmt.Errorf("expected options object")
		}

		optionsJson, err := args[1].JSONStringify()
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(optionsJson), &options); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(
		options.Method,
		uriString,
		strings.NewReader(options.Body),
	)
	if err != nil {
		return nil, err
	}

	for key, value := range options.Headers {
		req.Header.Set(key, value)
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(
		io.LimitReader(res.Body, maxResponseSize+1),
	)
	if err != nil {
		return nil, err
	}

	if len(body) > maxResponseSize {
		return nil, fmt.Errorf("response exceeds maximum size")
	}

	response := JsHttpResponse{
		Status:  res.StatusCode,
		Headers: res.Header,
		Body:    string(body),
		URL:     res.Request.URL.String(),
	}

	data, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}

	return this.Context().ParseJSON(string(data)), nil
}

func http_module(ctx *qjs.Context) *qjs.Value {
	module := ctx.NewObject()

	module.SetPropertyStr("request", ctx.Function(request))

	return module
}
