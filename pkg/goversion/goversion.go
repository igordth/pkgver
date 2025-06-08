package goversion

import (
	"github.com/pkg/errors"
	"math"
	"regexp"
	"strconv"
)

var (
	MinimumModVersion = Version("go 1.11")
	ErrInvalidVersion = errors.New("invalid go version")
)

type Version string

func IsValid(v string) bool {
	b, _ := regexp.MatchString(`^(go ?)?1\.(\d|\d{2}|\d{2}.\d{1,2})$`, v)
	return b
}

func (g Version) IsValid() bool {
	return IsValid(string(g))
}

func (g Version) num() int {
	if !g.IsValid() {
		return 0
	}
	c, err := regexp.Compile(`\d+`)
	if err != nil {
		return 0
	}
	r := c.FindAllString(string(g), -1)
	n := 0
	for i, v := range r {
		vInt, _ := strconv.Atoi(v)
		n += vInt * int(math.Pow(10, float64(4-i*2)))
	}
	return n
}

func (g Version) Equal(v Version) bool {
	return g.num() == v.num()
}

func (g Version) After(v Version) bool {
	return g.num() > v.num()
}

func (g Version) Before(v Version) bool {
	return g.num() < v.num()
}
