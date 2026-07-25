package main

import (
	"github.com/Portugal-vpv/golan/pkg/context"
	"github.com/Portugal-vpv/golan/pkg/logger"
)

const (
	bootstrap = "bootstrap"
	mai       = "main"
)

func main() {
	ctx := context.NewContext().
		WithFlow(bootstrap).
		WithLayer(mai)

	logger := logger.New()
	logger.LogInfo(*ctx, "Initializing main")
}
