package main

import (
	"os"

	lf "log"

	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/must"
)

func main() {
	preRunMain()
	if input == "pg" {
		scanDatabase()
		return
	}

	var inputSubs []string
	if isPipedStdin() {
		inputSubs = file.MustToSlice(os.Stdin)
	} else if input != "" {
		inputSubs = file.MustPathToSlice(input)
	}
	if err := subfuzz(inputSubs, outputFile); err != nil {
		log.Err.Fatalf("'subfuzz': %v", err)
	}
}

func preRunMain() {
	log.SetFlags(0)
	log.Err.SetFlags(lf.Lshortfile)
	if silent {
		log.Disable()
	}
}

func isPipedStdin() bool {
	fi := must.Eval(os.Stdin.Stat())
	return (fi.Mode() & os.ModeCharDevice) == 0
}
