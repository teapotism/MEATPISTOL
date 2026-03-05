package main

import (
	"fmt"

	"github.com/sfdcsec/meatpistol/cmd/gofuscate/testdata/foo"
)

func main() {
	fmt.Printf("Hello World!\n")
	fmt.Println(foo.Bar())
}