package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ayuxsys/pkg/log"

	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/request"
)

// subfuzz creates permuations from the provided subdomains using alterx
// it then resolves the subdomains using puredns
// if outputFile is empty it outputs to stdout instead
func subfuzz(subs []string, outputFile string) error {
	if len(subs) == 0 {
		return nil
	}

	s := shell{name: "alterx", stdin: strings.Join(subs, "\n"), stdout: io.Discard}
	altxFile := must.Eval(os.CreateTemp("", "alterx-*.txt"))
	altxFile.Close()
	defer must.Warn(os.Remove(altxFile.Name()))

	if err := s.execute("-o", altxFile.Name()); err != nil {
		return fmt.Errorf("error while creating permutations with alterx 'shell.Execute': %v", err)
	}

	return runPureDNS(altxFile.Name(), outputFile)
}

func runPureDNS(inputSubsPath string, outputFile string) error {
	resolversFile := filepath.Join(must.Eval(os.UserConfigDir()), "puredns", "resolvers.txt")
	must.Panic(setupResolver(resolversFile))

	shell := shell{name: "puredns", stdout: os.Stdout}

	args := []string{
		"resolve", inputSubsPath,
		"-r", resolversFile,
		"-l", strconv.Itoa(rateLimit),
		"-w", outputFile,
	}

	if err := shell.execute(args...); err != nil {
		return fmt.Errorf("'shell.execute': %v", err)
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
