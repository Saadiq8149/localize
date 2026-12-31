package api

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/fastschema/qjs"
)

func html_parse(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected html string")
	}

	doc, err := goquery.NewDocumentFromReader(
		strings.NewReader(args[0].String()),
	)
	if err != nil {
		return nil, err
	}

	return html_element(this.Context(), doc.Selection), nil
}

func html_element(ctx *qjs.Context, selection *goquery.Selection) *qjs.Value {
	element := ctx.NewObject()

	element.SetPropertyStr("text", ctx.Function(
		func(this *qjs.This) (*qjs.Value, error) {
			return this.Context().NewString(selection.Text()), nil
		},
	))

	element.SetPropertyStr("html", ctx.Function(
		func(this *qjs.This) (*qjs.Value, error) {
			result, err := selection.Html()
			if err != nil {
				return nil, err
			}

			return this.Context().NewString(result), nil
		},
	))

	element.SetPropertyStr("attr", ctx.Function(
		func(this *qjs.This) (*qjs.Value, error) {
			args := this.Args()

			if len(args) < 1 || !args[0].IsString() {
				return nil, fmt.Errorf("expected attribute name")
			}

			result, exists := selection.Attr(args[0].String())
			if !exists {
				return this.Context().NewNull(), nil
			}

			return this.Context().NewString(result), nil
		},
	))

	element.SetPropertyStr("select", ctx.Function(
		func(this *qjs.This) (*qjs.Value, error) {
			args := this.Args()

			if len(args) < 1 || !args[0].IsString() {
				return nil, fmt.Errorf("expected selector string")
			}

			ctx := this.Context()
			matches := selection.Find(args[0].String())
			result := ctx.NewArray()

			matches.Each(func(i int, match *goquery.Selection) {
				result.Value.SetPropertyIndex(
					int64(i),
					html_element(ctx, match),
				)
			})

			return result.Value, nil
		},
	))

	element.SetPropertyStr("selectOne", ctx.Function(
		func(this *qjs.This) (*qjs.Value, error) {
			args := this.Args()

			if len(args) < 1 || !args[0].IsString() {
				return nil, fmt.Errorf("expected selector string")
			}

			match := selection.Find(args[0].String()).First()

			if match.Length() == 0 {
				return this.Context().NewNull(), nil
			}

			return html_element(this.Context(), match), nil
		},
	))

	return element
}

func html_module(ctx *qjs.Context) *qjs.Value {
	module := ctx.NewObject()

	module.SetPropertyStr("parse", ctx.Function(html_parse))

	return module
}
