package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

var (
	ErrFetchResolver = errors.New("error while fetching resolver")
)

// subFuzz creates permuations from the provided subdomains using alterx if resolveOnly is false
// it then resolves the subdomains using puredns
// if outputFile is empty it outputs to stdout instead
func subFuzz(subs []string, outputFile string) error {
	if len(subs) == 0 {
		return nil
	}

	if resolveOnly {
		return runPureDNS(subs, outputFile)
	}

	return runPureDNS(runAlterx(subs), outputFile)
}

func runPureDNS(hostsToResolve []string, outputFile string) error {
	log.Info.Printf("resolving %d hosts using puredns", len(hostsToResolve))
	file, cleanup := file.TempFilePath()
	defer cleanup()

	strSubs := strings.Join(hostsToResolve, "\n")
	must.Panic(os.WriteFile(file, []byte(strSubs), 0644))

	if err := setupResolver(resolversURL); err != nil {
		return fmt.Errorf("%w: %v", ErrFetchResolver, err)
	}

	shell := shell{name: "puredns", stdout: os.Stdout}

	args := []string{
		"resolve", file,
		"-r", resolversFile,
		"-l", strconv.Itoa(rateLimit),
		"-w", outputFile,
	}

	if err := shell.execute(args...); err != nil {
		return fmt.Errorf("'shell.execute': %v", err)
	}

	return nil
}

// runAlterx runs alterx to create permutations on the provided subdomains
func runAlterx(subs []string) []string {
	var stdout bytes.Buffer

	s := shell{name: "alterx", stdin: strings.Join(subs, "\n"), stdout: &stdout}

	if err := s.execute(); err != nil {
		log.Err.Fatalf("error while creating permutations with alterx 'shell.Execute': %v", err)
	}

	return strings.Split(stdout.String(), "\n")
}

// runResub creates permutations on a single domain it uses the wordlist mode as tiny
func runResub(domain string) []string {
	var stdout bytes.Buffer

	s := shell{name: "resub", stdout: &stdout}

	if resubWordlistMode == "" {
		log.Warn.Println("no mode provided for creating wordlist through resub will fallback to 'tiny'")
		resubWordlistMode = "tiny"
	}

	if err := s.execute(domain, "-m", resubWordlistMode, "-i", "*"); err != nil {
		log.Err.Fatalf("error while creating permutations with resub 'shell.Execute': %v", err)
	}

	return strings.Split(stdout.String(), "\n")
}
