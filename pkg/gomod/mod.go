package gomod

import (
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"regexp"
	"strings"
)

var (
	ErrVersionNotSet = errors.New("version not set")
	ErrFindRequire   = errors.New("cant find require section")
)

type GoMod struct {
	log *zap.Logger
}

func New(log *zap.Logger) *GoMod {
	if log == nil {
		log = zap.NewNop()
	}
	return &GoMod{log.Named("mod")}
}

func (m *GoMod) GoVersion(b []byte) (string, error) {
	comp, err := regexp.Compile(`\ngo 1\..*\n`)
	if err != nil {
		return "", errors.Wrap(err, "regexp.Compile")
	}
	v := comp.FindString(string(b))
	if len(v) < 2 {
		return "", ErrVersionNotSet
	}
	return v[1 : len(v)-1], nil
}

func (m *GoMod) Require(b []byte, indirect *bool) (r []string, err error) {
	comp, _ := regexp.Compile(`(?s)require\s+\(([^)]+)`)
	requireSections := comp.FindAllString(string(b), -1)
	if len(requireSections) == 0 {
		return nil, nil
	}

	for _, requireSection := range requireSections {
		comp, _ = regexp.Compile(`\t(.*)`)
		for _, pp := range comp.FindAllStringSubmatch(requireSection, -1) {
			if len(pp) != 2 || indirect != nil && *indirect != strings.Contains(pp[1], "// indirect") {
				continue
			}
			linePkg := strings.ReplaceAll(pp[1], " // indirect", "")
			linePkg = strings.ReplaceAll(linePkg, " ", "@")
			r = append(r, linePkg)
		}
	}
	return
}
