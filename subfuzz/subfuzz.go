package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

// subfuzz creates permuations from the provided subdomains using alterx if resolveOnly is false
// it then resolves the subdomains using puredns
// if outputFile is empty it outputs to stdout instead
func subfuzz(subs []string, outputFile string) error {
	if len(subs) == 0 {
		return nil
	}

	if resolveOnly {
		file, cleanup := file.TempFilePath()
		defer cleanup()

		strSubs := strings.Join(subs, "\n")
		must.Panic(os.WriteFile(file, []byte(strSubs), 0644))

		return runPureDNS(file, outputFile)
	}

	return runPureDNS(runAlterx(subs), outputFile)
}

func runPureDNS(hostsToResolve string, outputFile string) error {
	if err := setupResolver(); err != nil {
		return fmt.Errorf("error while fetching resolver: %v", err)
	}

	shell := shell{name: "puredns", stdout: os.Stdout}

	args := []string{
		"resolve", hostsToResolve,
		"-r", resolversFile,
		"-l", strconv.Itoa(rateLimit),
		"-w", outputFile,
	}

	log.Info.Printf("resolving %q using PureDNS", hostsToResolve)
	if err := shell.execute(args...); err != nil {
		return fmt.Errorf("'shell.execute': %v", err)
	}

	return nil
}

func runAlterx(subs []string) (outputPath string) {
	s := shell{name: "alterx", stdin: strings.Join(subs, "\n"), stdout: io.Discard}
	altxFile := must.Eval(os.CreateTemp("", "alterx-*.txt"))
	altxFile.Close()
	defer must.Warn(os.Remove(altxFile.Name()))

	if err := s.execute("-o", altxFile.Name()); err != nil {
		log.Err.Fatalf("error while creating permutations with alterx 'shell.Execute': %v", err)
	}

	return altxFile.Name()
}
