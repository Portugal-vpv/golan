package context

import (
	"context"
	"errors"
)

type CustomContext struct {
	context.Context
}

const (
	flow  string = "flow"
	layer string = "layer"
)

func NewContext() CustomContext {
	return CustomContext{Context: context.Background()}
}

func (c CustomContext) WithFlow(val string) CustomContext {
	return CustomContext{Context: context.WithValue(c.Context, flow, val)}
}

func (c CustomContext) WithLayer(val string) CustomContext {
	return CustomContext{Context: context.WithValue(c.Context, layer, val)}
}

func (c CustomContext) GetFlow() (string, error) {
	val, ok := c.Context.Value(flow).(string)
	if !ok {
		return "", errors.New("Could not get key from context")
	}
	return val, nil
}

func (c CustomContext) GetLayer() (string, error) {
	val, ok := c.Context.Value(layer).(string)
	if !ok {
		return "", errors.New("Could not get key from context")
	}
	return val, nil
}
