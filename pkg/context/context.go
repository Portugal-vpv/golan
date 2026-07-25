package context

import (
	"context"
	"errors"
)

type CustomContext struct {
	context.Context
}

type Flow string
type Layer string

const (
	flow  Flow  = "flow"
	layer Layer = "layer"
)

func NewContext() CustomContext {
	return CustomContext{Context: context.Background()}
}

func (c CustomContext) WithFlow(val Flow) CustomContext {
	return CustomContext{Context: context.WithValue(c.Context, flow, val)}
}

func (c CustomContext) WithLayer(val Layer) CustomContext {
	return CustomContext{Context: context.WithValue(c.Context, layer, val)}
}

func (c CustomContext) GetFlow(key string) (string, error) {
	val, ok := c.Value(key).(string)
	if !ok {
		return "", errors.New("Could not get key from context")
	}
	return val, nil
}

func (c CustomContext) GetLayer(key string) (string, error) {
	val, ok := c.Value(key).(string)
	if !ok {
		return "", errors.New("Could not get key from context")
	}
	return val, nil
}
