package addon

import (
	"context"
	"encoding/json"
)

type Request struct {
	Resource string
	Id       string
	Extra    map[string]string
}

type Addon struct {
	Id     string
	JsFile string
}

func (a *Addon) Call(ctx context.Context, req Request) (json.RawMessage, error) {
	return nil, nil
}
