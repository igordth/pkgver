package gomod

import (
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

func TestMod_GoVersion(t *testing.T) {
	b := []byte(`module some

go 1.22.0

require (
	github.com/google/subcommands v1.2.0
	github.com/pkg/errors v0.9.1
	go.uber.org/zap v1.27.0
	gotest.tools/go v1.5.2
)`)

	mod := New(tLog)
	r, err := mod.GoVersion(b)
	assert.NilError(t, err)
	assert.Equal(t, r, "go 1.22.0")
}

func TestMod_Require(t *testing.T) {
	b := []byte(`module some

go 1.22.0

require (
	github.com/google/subcommands v1.2.0
	github.com/pkg/errors v0.9.1
	github.com/google/go-cmp v0.5.9 // indirect
)

require (
	github.com/mattn/go-runewidth v0.0.16 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
)
`)
	mod := New(tLog)

	rr, err := mod.Require(b, nil)
	assert.NilError(t, err)
	assert.DeepEqual(t, rr, []string{"github.com/google/subcommands@v1.2.0", "github.com/pkg/errors@v0.9.1", "github.com/google/go-cmp@v0.5.9", "github.com/mattn/go-runewidth@v0.0.16", "github.com/rivo/uniseg@v0.4.7"})

	f := false
	rr, err = mod.Require(b, &f)
	assert.NilError(t, err)
	assert.DeepEqual(t, rr, []string{"github.com/google/subcommands@v1.2.0", "github.com/pkg/errors@v0.9.1"})

	f = true
	rr, err = mod.Require(b, &f)
	assert.NilError(t, err)
	assert.DeepEqual(t, rr, []string{"github.com/google/go-cmp@v0.5.9", "github.com/mattn/go-runewidth@v0.0.16", "github.com/rivo/uniseg@v0.4.7"})
}
