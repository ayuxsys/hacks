package main

import (
	"os"

	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/must"
)

func main() {
	if input == "pg" {
		scanDatabase()
		return
	}

	var f *os.File
	defer f.Close()
	f = must.Eval(os.Open(input))

	if err := subfuzz(file.MustToSlice(f), outputFile); err != nil {
		log.Err.Fatalf("'subfuzz': %v", err)
	}
}
