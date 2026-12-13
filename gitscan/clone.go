package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/ayuxsys/pkg/shell"
)

// clone clones a git repository from it's repoURL
// it spawn git cli using os/exec internally
func clone(repoURL string, outputPath string) error {
	if repoURL == "" {
		return nil
	}

	var stderr bytes.Buffer
	shell := &shell.Shell{Name: "git", Stderr: &stderr, Stdout: os.Stdout}

	if err := shell.Execute("clone", repoURL, outputPath); err != nil {
		return fmt.Errorf("%w: stderr=%v", err, stderr.String())
	}

	return nil
}
