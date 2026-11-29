package main

import (
	"log"
	"os"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/must"
)

func main() {
	var f *os.File
	defer f.Close()
	f = must.Eval(os.Open(input))

	if err := subfuzz(file.MustToSlice(f), outputFile); err != nil {
		log.Fatalf("'subfuzz': %v", err)
	}
}
