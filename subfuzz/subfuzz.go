package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/request"
)

func subfuzz(subs []string, outputFile string) error {
	s := shell{name: "alterx", stdin: strings.Join(subs, "\n")}
	permtsFile := must.Eval(os.CreateTemp("", "alterx-*.txt"))
	defer must.Panic(os.Remove(permtsFile.Name()))
	defer permtsFile.Close()

	if _, err := s.execute("-o", permtsFile.Name()); err != nil {
		return fmt.Errorf("error while creating permutations with alterx 'shell.Execute': %v", err)
	}

	s = shell{name: "puredns"}

	resolversFile := filepath.Join(must.Eval(os.UserConfigDir()), "puredns", "resolvers.txt")
	must.Panic(setupResolver(resolversFile))

	if _, err := s.execute("resolve", permtsFile.Name(), "-r", resolversFile, "-l", strconv.Itoa(rateLimit), "-w", outputFile); err != nil {
		return fmt.Errorf("error while fuzzing subdomains with puredns 'shell.Execute': %v", err)
	}
	return nil
}

// setupResolver sets up the resolver file to the provided path
func setupResolver(path string) error {
	return os.WriteFile(path, fetchLatestResolver(), 0644)
}

// fetchLatestResolver fetches a list of resolver from 'resolversURL' (must be seperated by newline)
func fetchLatestResolver() []byte {
	resp, err := request.SimpleGet(resolversURL)
	if err != nil {
		log.Fatalf("error while fetching resolvers url: %v", err)
	}
	return resp
}
