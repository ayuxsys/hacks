package main

import (
	"log"

	"github.com/ayuxsys/hacks/resub/cmd"
)

func main() {
	if err := cmd.Root.Execute(); err != nil {
		log.Fatal(err.Error())
	}
}
