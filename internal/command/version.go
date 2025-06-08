package command

import (
	"context"
	"flag"
	"fmt"
	"github.com/google/subcommands"
	"github.com/igordth/pkgver/pkg/gomod"
	"github.com/igordth/pkgver/pkg/goproxy"
	"github.com/pkg/errors"
	"strings"
)

/*
Version - show go version for package
use like: pkgver version <package>[@<version>]
*/
type Version struct {
	*goproxy.GoProxy
	*gomod.GoMod
}

func (*Version) Name() string {
	return "version"
}

func (*Version) Synopsis() string {
	return "Show go version for package"
}

func (*Version) Usage() string {
	return "version <package>[@<version>]"
}

func (v *Version) SetFlags(f *flag.FlagSet) {}

func (v *Version) Execute(ctx context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	args := f.Args()
	if len(args) != 1 {
		fmt.Println(v.Usage())
		return subcommands.ExitUsageError
	}

	pkg, ver, err := v.getPkgAndVersion(ctx, args[0])
	if err != nil {
		fmt.Println(err)
		return subcommands.ExitFailure
	}

	modB, err := v.GoProxy.Mod(ctx, pkg, ver)
	if err != nil {
		fmt.Println(err)
		return subcommands.ExitFailure
	}

	goV, err := v.GoMod.GoVersion(modB)
	if err != nil {
		fmt.Println(err)
		return subcommands.ExitFailure
	}

	fmt.Println(goV)

	return subcommands.ExitSuccess
}

func (v *Version) getPkgAndVersion(ctx context.Context, arg string) (pkg string, ver string, err error) {
	tmp := strings.Split(arg, "@")
	pkg = tmp[0]
	switch len(tmp) {
	case 1:
	case 2:
		ver = tmp[1]
		return
	default:
		return "", "", fmt.Errorf("invalid argument")
	}

	// get latest version
	info, err := v.GoProxy.Latest(ctx, pkg)
	if err != nil {
		return "", "", errors.New("can't get latest version")
	}

	return pkg, info.Version, nil
}
