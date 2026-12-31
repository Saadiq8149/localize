package api

import (
	"fmt"

	"github.com/fastschema/qjs"
)

func log(this *qjs.This) (*qjs.Value, error) {
	args := make([]any, 0, len(this.Args()))

	for _, arg := range this.Args() {
		args = append(args, arg.String())
	}

	fmt.Print("JS: ")
	fmt.Println(args...)

	return this.Context().NewUndefined(), nil
}
