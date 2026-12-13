package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/shell"
)

type Scanner struct {
	Directory string
}

// runs govulncheck cli on a folder
func GoVulnCheck(dir string) error {
	var stderr bytes.Buffer
	var stdout bytes.Buffer

	shell := &shell.Shell{Name: "govulncheck", Stdout: &stdout, Stderr: &stderr}

	if err := shell.Execute(filepath.Join(dir, "...")); err != nil {
		return fmt.Errorf("%w: %v", err, stderr.String())
	}

	return nil
}

// IsGoProj looks for any *.go file in a directory if found it returns true
func IsGoProj(dir string) bool {
	entires := must.Eval(os.ReadDir(dir))
	for _, entry := range entires {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			return true
		}
	}
	return false
}
