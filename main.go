package main

import (
	"github.com/VOID404/go-branches/serviceA"
	"github.com/VOID404/go-branches/serviceB"
	"github.com/VOID404/go-branches/serviceC"
)

func main() {
	serviceA.Hello()
	serviceB.Hello()
	serviceC.Hello()
}
