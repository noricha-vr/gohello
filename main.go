package main

import (
	"fmt"
	"os"
)

const defaultName = "world"

func main() {
	name := defaultName
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	fmt.Printf("Hello, %s!\n", name)
}
