package main

import (
	"os"

	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/must"
	"github.com/joho/godotenv"
)

func main() {
	var f *os.File
	defer f.Close()
	f = must.Eval(os.Open(input))

	if err := subfuzz(file.MustToSlice(f), outputFile); err != nil {
		log.Fatalf("'subfuzz': %v", err)
	}
}

func scanDatabase() {
	if err := godotenv.Load(envPath); err != nil {
		log
	}
	conn := ConnnectDatabase()
}
