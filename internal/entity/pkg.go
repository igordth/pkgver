package entity

import (
	"context"
	"fmt"
	"github.com/igordth/pkgver/pkg/gomod"
	"github.com/igordth/pkgver/pkg/goproxy"
	"github.com/igordth/pkgver/pkg/goversion"
	"github.com/pkg/errors"
	"strings"
)

var (
	ErrInvalidPkgFormat = errors.New("invalid package format")

	goProxy = goproxy.New(nil, nil)
	goMod   = gomod.New(nil)
)

type PkgRecipient struct {
	*goproxy.GoProxy
	*gomod.GoMod
}

func NewRecipient(p *goproxy.GoProxy, m *gomod.GoMod) *PkgRecipient {
	return &PkgRecipient{p, m}
}

type Pkg struct {
	Path string
	goproxy.VersionInfo
	GoVersion goversion.Version
	Mode      []byte
}

func getPkg(ctx context.Context, pkg string, gp *goproxy.GoProxy, gm *gomod.GoMod) (p Pkg, err error) {
	sp := strings.Split(pkg, "@")
	if len(sp) != 2 {
		return p, ErrInvalidPkgFormat
	}
	p.Path = sp[0]
	p.Version = sp[1]

	info, err := gp.Info(ctx, p.Path, p.Version)
	if err != nil {
		return
	}
	p.VersionInfo = *info

	p.Mode, err = gp.Mod(ctx, p.Path, p.Version)
	if err != nil {
		return
	}

	goVer, err := gm.GoVersion(p.Mode)
	switch {
	case errors.Is(err, gomod.ErrVersionNotSet):
		p.GoVersion = goversion.MinimumModVersion
		err = nil
	case err != nil:
		return
	default:
		p.GoVersion = goversion.Version(goVer)
	}

	if !p.GoVersion.IsValid() {
		return p, errors.WithMessagef(goversion.ErrInvalidVersion, "go version: %s", p.GoVersion)
	}

	return
}

func (r *PkgRecipient) Pkg(ctx context.Context, pkg string) (p Pkg, err error) {
	return getPkg(ctx, pkg, r.GoProxy, r.GoMod)
}

func NewPkg(ctx context.Context, pkg string) (p Pkg, err error) {
	return getPkg(ctx, pkg, goProxy, goMod)
}

func (p Pkg) String() string {
	return fmt.Sprintf("%s@%s", p.Path, p.Version)
}
