package main

import (
	"context"
	"flag"
	"github.com/google/subcommands"
	"github.com/igordth/pkgver/internal/command"
	"github.com/igordth/pkgver/internal/entity"
	"github.com/igordth/pkgver/pkg/gomod"
	"github.com/igordth/pkgver/pkg/goproxy"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
)

func main() {
	ctx := context.Background()

	// logger
	logAtomic := zap.NewAtomicLevelAt(zap.WarnLevel)
	encoderCfg := zap.NewDevelopmentEncoderConfig()
	encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	log := zap.New(zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		logAtomic,
	))

	// packages
	gp := goproxy.New(nil, log)
	gm := gomod.New(log)
	pkgRec := entity.NewRecipient(gp, gm)

	// verbose flag
	verbose := flag.Bool("v", false, "verbose output")

	subcommands.Register(subcommands.HelpCommand(), "")
	subcommands.Register(subcommands.FlagsCommand(), "")
	subcommands.Register(subcommands.CommandsCommand(), "")

	// commands
	subcommands.Register(&command.Version{GoProxy: gp, GoMod: gm}, "")
	subcommands.Register(&command.List{GoProxy: gp, GoMod: gm}, "")
	subcommands.Register(&command.Latest{GoProxy: gp, GoMod: gm}, "")
	subcommands.Register(&command.Mod{PkgRecipient: pkgRec, Log: log}, "")

	// parse input
	flag.Parse()

	// set log to debug level for verbose flag
	if verbose != nil && *verbose {
		logAtomic.SetLevel(zap.DebugLevel)
	}

	os.Exit(int(subcommands.Execute(ctx)))
}
