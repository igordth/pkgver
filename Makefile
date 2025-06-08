# List off commands
list:
	@grep '^[^[:space:]].*:' Makefile | grep -Eo '^[^:]*'

# Run with command like this > make run cmd="print some text"
run:
	go run github.com/igordth/pkgver/cmd/pkgver $(cmd)