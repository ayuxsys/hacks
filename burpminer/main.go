package main

import (
	"github.com/ayuxsys/hacks/burpminer/cmd"
	"github.com/ayuxsys/hacks/burpminer/internal/log"
)

func main() {
	if err := cmd.Root.Execute(); err != nil {
		log.Error.Fatal(err)
	}
}
