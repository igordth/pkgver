package command

import (
	"context"
	"flag"
	"fmt"
	"github.com/fatih/color"
	"github.com/google/subcommands"
	"github.com/igordth/pkgver/internal/entity"
	"github.com/igordth/pkgver/pkg/goversion"
	"github.com/jedib0t/go-pretty/v6/progress"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"go.uber.org/zap"
	"os"
	"time"
)

type Mod struct {
	*entity.PkgRecipient
	file          string
	onlyIndirect  bool
	onlyRequired  bool
	showRecommend bool
	goVer         goversion.Version
	Log           *zap.Logger
	progress      progress.Writer
}

func (m *Mod) Name() string {
	return "mod"
}

func (m *Mod) Synopsis() string {
	return "go.mod file analysis"
}

func (m *Mod) Usage() string {
	return "mod [-f <file>] [-i|-r] [-a]"
}

func (m *Mod) SetFlags(f *flag.FlagSet) {
	f.StringVar(&m.file, "f", "go.mod", "Used file. By default, read from go.mod file")
	f.BoolVar(&m.onlyIndirect, "i", false, "Analysis only indirect packages")
	f.BoolVar(&m.onlyRequired, "r", false, "Analysis excluding indirect packages")
	f.BoolVar(&m.showRecommend, "a", false, "Show the recommended version (more slowly)")
	m.init()
}

func (m *Mod) init() {
	// progress
	m.progress = progress.NewWriter()
	m.progress.SetAutoStop(true)
	m.progress.Style().Colors = progress.StyleColorsExample
	m.progress.SetUpdateFrequency(time.Millisecond * 50)
	go m.progress.Render()
}

func (m *Mod) Execute(ctx context.Context, _ *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	//m.progress.SetNumTrackersExpected(1)
	tracker := progress.Tracker{
		Message:            fmt.Sprintf("read %s file", m.file),
		RemoveOnCompletion: true,
		Total:              3,
		Units:              progress.UnitsDefault,
	}
	m.progress.AppendTracker(&tracker)

	modB, err := os.ReadFile(m.file)
	if err != nil {
		tracker.MarkAsErrored()
		color.Red("failed to read file %s: %v\n", m.file, err)
		return subcommands.ExitFailure
	}
	time.Sleep(time.Second)
	tracker.Increment(1)
	m.Log.Debug("successfully read file", zap.String("file", m.file))

	tracker.UpdateMessage(fmt.Sprintf("get go version from %s", m.file))
	goV, err := m.GoMod.GoVersion(modB)
	if err != nil {
		tracker.MarkAsErrored()
		fmt.Printf("failed to parse go version: %v\n", err)
		return subcommands.ExitFailure
	}
	time.Sleep(time.Second)
	tracker.Increment(1)
	m.Log.Debug("successfully parse go version from file", zap.String("go", goV))

	tracker.UpdateMessage(fmt.Sprintf("check is valid %s", goV))
	m.goVer = goversion.Version(goV)
	if !m.goVer.IsValid() {
		tracker.MarkAsErrored()
		color.Red("parsed go version is not valid: %s", goV)
		return subcommands.ExitFailure
	}
	time.Sleep(time.Second)
	tracker.Increment(1)
	time.Sleep(time.Millisecond * 50) // wait for update tracker

	m.Log.Debug("go version is valid")

	color.Yellow("Your go version is %s", m.goVer)

	var indirect *bool
	if m.onlyIndirect || m.onlyRequired {
		indirect = &m.onlyIndirect
	}
	pkgs, err := m.GoMod.Require(modB, indirect)
	if err != nil {
		color.Red("failed to parse require section: %v\n", err)
		return subcommands.ExitFailure
	}
	m.Log.Debug("successfully parse require section", zap.Int("sections", len(pkgs)))

	// init table
	tbl := table.NewWriter()
	tbl.SetOutputMirror(os.Stdout)

	// header row
	tbl.AppendHeader(table.Row{"package", "tag", "go version", "status", "recommend tag"})

	for _, p := range pkgs {

		pkg, err := m.PkgRecipient.Pkg(ctx, p)
		if err != nil {
			color.Red("failed to create pkg from %s with error: %s\n", p, err.Error())
			return subcommands.ExitFailure
		}

		status := text.FgGreen.Sprint("OK")
		if pkg.GoVersion.After(m.goVer) {
			status = text.FgRed.Sprint("NOT OK")
		}

		// get recommend
		rPkg, err := m.getRecommend(ctx, pkg)
		if err != nil {
			color.Red("failed to get recommend for %s: %s\n", p, err.Error())
			return subcommands.ExitFailure
		}

		tbl.AppendRow(table.Row{pkg.Path, pkg.Version, pkg.GoVersion, status, rPkg.Version})
	}

	// render table
	tbl.Render()

	color.Green("Done!")

	return subcommands.ExitSuccess
}

func (m *Mod) getRecommend(ctx context.Context, pkg entity.Pkg) (rPkg entity.Pkg, err error) {
	if !m.showRecommend {
		rPkg.Version = "-"
		return
	}
	log := m.Log.With(zap.String("package", pkg.Path))
	// get list of tags for package
	list, err := m.GoProxy.List(ctx, pkg.Path)
	if err != nil {
		return
	}
	needOld := pkg.GoVersion.After(m.goVer)
	rPkg = pkg
	log.Info("is need old", zap.Bool("needOld", needOld), zap.Any("pkg_go", pkg.GoVersion), zap.Any("need_go", m.goVer))

	for _, tag := range list {
		if tag == pkg.Version {
			continue
		}

		p, err := m.PkgRecipient.Pkg(ctx, fmt.Sprintf("%s@%s", pkg.Path, tag))
		if err != nil {
			return rPkg, err
		}

		switch {
		case needOld && p.Time.After(pkg.Time):
			continue
		case !needOld && p.Time.Before(pkg.Time):
			continue
		case rPkg.Time.Before(pkg.Time):
			continue
		default:
			rPkg = p
		}

	}

	return
}
