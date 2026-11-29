package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/request"
)

func subfuzz(subs []string, outputFile string) error {
	if len(subs) == 0 {
		return nil
	}

	var stdoutOutput bool
	if outputFile == "" {
		outputFile = filepath.Join(os.TempDir(), rand.Text())
		defer must.Warn(os.Remove(outputFile))
		stdoutOutput = true
	}

	s := shell{name: "alterx", stdin: strings.Join(subs, "\n")}
	altxFile := must.Eval(os.CreateTemp("", "alterx-*.txt"))
	altxFile.Close()
	defer must.Warn(os.Remove(altxFile.Name()))

	if _, err := s.execute("-o", altxFile.Name()); err != nil {
		return fmt.Errorf("error while creating permutations with alterx 'shell.Execute': %v", err)
	}

	s = shell{name: "puredns"}

	resolversFile := filepath.Join(must.Eval(os.UserConfigDir()), "puredns", "resolvers.txt")
	must.Panic(setupResolver(resolversFile))

	if _, err := s.execute("resolve", altxFile.Name(), "-r", resolversFile, "-l", strconv.Itoa(rateLimit), "-w", outputFile); err != nil {
		return fmt.Errorf("error while fuzzing subdomains with puredns 'shell.Execute': %v", err)
	}
	log.OK.Println("wrote to", outputFile)

	if stdoutOutput {
		for _, s := range file.MustPathToSlice(outputFile) {
			fmt.Println(s)
		}
	}

	return nil
}

// setupResolver fetches and write a list of resolvers to the provided path
func setupResolver(path string) error {
	return os.WriteFile(path, fetchLatestResolver(), 0644)
}

// fetchLatestResolver fetches a list of resolver from 'resolversURL' (must be seperated by newline)
func fetchLatestResolver() []byte {
	resp, err := request.SimpleGet(resolversURL)
	if err != nil {
		log.Err.Fatalf("error while fetching resolvers url: %v", err)
	}
	return resp
}
