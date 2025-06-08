package goproxy

import (
	"context"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gotest.tools/v3/assert"
	"os"
	"testing"
)

var tLog = zap.New(zapcore.NewCore(
	zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()),
	zapcore.AddSync(os.Stdout),
	zap.NewAtomicLevelAt(zap.DebugLevel),
))

func TestProxyGo_List(t *testing.T) {
	pg := New(nil, tLog)
	tags, err := pg.List(context.Background(), "go.uber.org/zap")
	assert.NilError(t, err)
	for _, tag := range tags {
		tLog.Debug(tag)
	}
	tLog.Debug("List", zap.Any("tags", tags))
}

func TestProxyGo_Mod(t *testing.T) {
	pg := New(nil, tLog)
	r, err := pg.Mod(context.Background(), "go.uber.org/zap", "v1.27.0")
	assert.NilError(t, err)
	tLog.Debug("Mod", zap.ByteString("r", r))
}

func TestProxyGo_Info(t *testing.T) {
	pg := New(nil, tLog)
	r, err := pg.Info(context.Background(), "go.uber.org/zap", "v1.27.0")
	assert.NilError(t, err)
	tLog.Debug("Info", zap.Any("r", r))
}

func TestProxyGo_Latest(t *testing.T) {
	pg := New(nil, tLog)
	r, err := pg.Latest(context.Background(), "go.uber.org/zap")
	assert.NilError(t, err)
	tLog.Debug("Latest", zap.Any("r", r))
}
