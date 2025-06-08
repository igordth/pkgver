package command

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"time"

	"github.com/google/subcommands"
	"github.com/igordth/pkgver/pkg/gomod"
	"github.com/igordth/pkgver/pkg/goproxy"
	"github.com/igordth/pkgver/pkg/goversion"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/pkg/errors"
)

type pkgEntity struct {
	path      string
	version   string
	goVersion string
	time      time.Time
}

func (e pkgEntity) row(withGo, withTime bool) (r table.Row) {
	r = append(r, e.version)
	if withGo {
		r = append(r, e.goVersion)
	}
	if withTime {
		r = append(r, e.time.Format("2006-01-02 15:04:05"))
	}
	return r
}

type exeResponse []pkgEntity

func (er exeResponse) table(withGo, withTime bool) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	header := table.Row{"package ver"}
	if withGo {
		header = append(header, "go ver")
	}
	if withTime {
		header = append(header, "time")
	}
	t.AppendHeader(header)
	for _, e := range er {
		t.AppendRow(e.row(withGo, withTime))
	}
	t.Render()
}

type List struct {
	*goproxy.GoProxy
	*gomod.GoMod
	showGoVersion bool
	showDate      bool
	goVer         string
}

func (*List) Name() string {
	return "list"
}

func (*List) Synopsis() string {
	return "Show list of package versions"
}

func (*List) Usage() string {
	return `list [-s] [-t] [-g <version>] [-a|-d] <package>`
}

func (v *List) SetFlags(f *flag.FlagSet) {
	f.BoolVar(&v.showGoVersion, "s", false, "show go version")
	f.BoolVar(&v.showDate, "t", false, "show date time")
	f.BoolVar(&v.showDate, "a", false, "sort by date time asc by default is desc")
	f.StringVar(&v.goVer, "g", "", "for go version like 1.18 or 1.18.1")
}

func (v *List) validUsage(f *flag.FlagSet) bool {
	if f.NArg() != 1 {
		fmt.Println("wrong arguments - must by 1")
		return false
	}
	if v.goVer != "" && !goversion.IsValid(v.goVer) {
		fmt.Println("wrong go version format")
		return false
	}
	return true
}

func (v *List) Execute(ctx context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	if !v.validUsage(f) {
		fmt.Println(v.Usage())
		return subcommands.ExitUsageError
	}

	pkg := f.Arg(0)

	list, err := v.GoProxy.List(ctx, pkg)
	if err != nil {
		fmt.Println(err)
		return subcommands.ExitFailure
	}

	// create exec response
	res := make(exeResponse, 0, len(list))
	for _, tag := range list {
		el, err := v.elementInfo(ctx, pkg, tag)
		if err != nil {
			fmt.Println(err)
			return subcommands.ExitFailure
		}
		res = append(res, el)
	}

	// sorting response
	sort.Slice(res, func(i, j int) bool {
		// todo not working
		aFlag := f.Lookup("a")
		if aFlag != nil && aFlag.Value.String() == "true" {
			return res[i].time.Before(res[j].time)
		}
		return res[i].time.After(res[j].time)
	})

	// filter by
	res = slices.DeleteFunc(res, func(e pkgEntity) bool {
		// go version
		if v.goVer != "" {
			fGoVer := goversion.Version(v.goVer)
			eGoVer := goversion.Version(e.goVersion)
			return !eGoVer.IsValid() || fGoVer.Before(eGoVer)
		}
		return false
	})

	// show result
	res.table(v.showGoVersion, v.showDate)

	return subcommands.ExitSuccess
}

func (v *List) elementInfo(ctx context.Context, pkg, pkgVer string) (s pkgEntity, err error) {
	s.version = pkgVer
	info, err := v.GoProxy.Info(ctx, pkg, pkgVer)
	if err != nil {
		return
	}
	s.time = info.Time
	if !v.showGoVersion && v.goVer == "" {
		return
	}

	modB, err := v.GoProxy.Mod(ctx, pkg, pkgVer)
	if err != nil {
		return
	}
	s.goVersion, err = v.GoMod.GoVersion(modB)
	switch {
	case errors.Is(err, gomod.ErrVersionNotSet):
		s.goVersion = "UNDEFINED"
		err = nil
	}

	return
}
