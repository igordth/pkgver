package goversion

import (
	"fmt"
	"testing"
)

func TestIsValid(t *testing.T) {
	ver1 := Version("go 1.9")
	ver2 := Version("1.18")

	fmt.Println(ver1.IsValid())

	fmt.Println(ver1.num())
	fmt.Println(ver2.num())
	//fmt.Println(ver1.Before(ver2))
	//fmt.Println(ver1.After(ver2))
	//fmt.Println(ver1.Equal(ver2))
}
