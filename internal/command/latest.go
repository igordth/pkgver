package command

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sort"

	"github.com/google/subcommands"
	"github.com/igordth/pkgver/pkg/gomod"
	"github.com/igordth/pkgver/pkg/goproxy"
	"github.com/igordth/pkgver/pkg/goversion"
	"github.com/pkg/errors"
)

type Latest struct {
	*goproxy.GoProxy
	*gomod.GoMod
	goVer string
}

func (l *Latest) Name() string {
	return "latest"
}

func (l *Latest) Synopsis() string {
	return "Return latest version of package for go version set by -g or for yours version if -g not set"
}

func (l *Latest) Usage() string {
	return `latest [-g <version>] <package>`
}

func (l *Latest) SetFlags(f *flag.FlagSet) {
	f.StringVar(&l.goVer, "g", runtime.Version(), "for go version like 1.18 or 1.18.1")
}

func (l *Latest) validUsage(f *flag.FlagSet) bool {
	if f.NArg() != 1 {
		fmt.Println("wrong arguments - must by 1 <package>")
		return false
	}
	if l.goVer != "" && !goversion.IsValid(l.goVer) {
		fmt.Println("wrong go version format")
		return false
	}
	return true
}

func (l *Latest) Execute(ctx context.Context, f *flag.FlagSet, args ...interface{}) subcommands.ExitStatus {
	if !l.validUsage(f) {
		fmt.Println(l.Usage())
		return subcommands.ExitUsageError
	}

	pkg := f.Arg(0)

	list, err := l.GoProxy.List(ctx, pkg)
	if err != nil {
		fmt.Println(err)
		return subcommands.ExitFailure
	}

	// create exec response
	res := make(exeResponse, 0, len(list))
	for _, tag := range list {
		el, err := l.elementInfo(ctx, pkg, tag)
		if err != nil {
			fmt.Println(err)
			return subcommands.ExitFailure
		}
		res = append(res, el)
	}

	// sorting response by desc
	sort.Slice(res, func(i, j int) bool {
		return res[i].time.After(res[j].time)
	})

	for _, el := range res {
		b, err := l.appropriate(ctx, el)
		switch {
		case err != nil:
			fmt.Println(err)
			return subcommands.ExitFailure
		case b:
			fmt.Println(el.version)
			return subcommands.ExitSuccess
		}
	}

	fmt.Println("can`t find needed version of package")

	return subcommands.ExitSuccess
}

func (l *Latest) elementInfo(ctx context.Context, pkg, pkgVer string) (s pkgEntity, err error) {
	s = pkgEntity{
		path:    pkg,
		version: pkgVer,
	}
	info, err := l.GoProxy.Info(ctx, pkg, pkgVer)
	if err != nil {
		return
	}
	s.time = info.Time
	return
}

func (l *Latest) appropriate(ctx context.Context, el pkgEntity) (bool, error) {
	modB, err := l.GoProxy.Mod(ctx, el.path, el.version)
	if err != nil {
		return false, err
	}
	el.goVersion, err = l.GoMod.GoVersion(modB)
	switch {
	case errors.Is(err, gomod.ErrVersionNotSet):
		return false, nil
	case err != nil:
		return false, err
	case !goversion.IsValid(el.goVersion):
		return false, nil
	}
	neededVersion := goversion.Version(l.goVer)
	pkgGoVersion := goversion.Version(el.goVersion)
	return neededVersion.After(pkgGoVersion) || neededVersion.Equal(pkgGoVersion), nil
}
