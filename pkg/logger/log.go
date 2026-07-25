package logger

import (
	"fmt"

	"github.com/Portugal-vpv/golan/pkg/context"
	"go.uber.org/zap"
)

const format = "[flow: %s][layer: %s][msg: %s]"
const layer = "layer"
const flow = "flow"

type logger struct {
	sugar *zap.SugaredLogger
}

func New() *logger {
	return &logger{
		sugar: bootstrapLog(),
	}
}

func bootstrapLog() *zap.SugaredLogger {
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	sugar := logger.Sugar()
	sugar.Info("Logger service bootstrapped")
	return sugar
}

func (l logger) LogInfo(ctx context.CustomContext, args ...interface{}) {
	lay, _ := ctx.GetLayer(layer)
	fl, _ := ctx.GetFlow(flow)
	msg := fmt.Sprintf(format, fl, lay, args[0])
	l.sugar.Info(msg, args)
}

func (l logger) LogError(ctx context.CustomContext, args ...interface{}) {
	lay, _ := ctx.GetLayer(layer)
	fl, _ := ctx.GetFlow(flow)
	msg := fmt.Sprintf(format, fl, lay, args[0])
	l.sugar.Error(msg, args)
}
