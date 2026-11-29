package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/ayuxsys/pkg/log"
)

type shell struct {
	name  string
	stdin string
}

func (s shell) execute(args ...string) ([]string, error) {
	cmd := exec.Command(s.name, args...)
	if s.stdin != "" {
		cmd.Stdin = strings.NewReader(s.stdin)
	}

	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	var stderr bytes.Buffer
	switch stderrLogFile {
	case "":
		cmd.Stderr = io.MultiWriter(&stderr, os.Stderr)
	default:
		file, err := os.OpenFile(stderrLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("error opening stderr log file: %v", err)
		}
		defer file.Close()
		cmd.Stderr = io.MultiWriter(&stderr, file)
	}

	log.Info.Printf("running command: %q", cmd.String())
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("stderr=%q, err=%v", stderr.String(), err)
	}

	return strings.Split(stdout.String(), "\n"), nil
}
