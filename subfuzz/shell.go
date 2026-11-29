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
	name   string
	stdin  string
	stdout io.Writer
}

func (s shell) execute(args ...string) error {
	cmd := exec.Command(s.name, args...)
	if s.stdin != "" {
		cmd.Stdin = strings.NewReader(s.stdin)
	}

	if s.stdout != nil {
		cmd.Stdout = s.stdout
	}

	var stderr bytes.Buffer
	switch stderrLogFile {
	case "":
		if !silent {
			cmd.Stderr = io.MultiWriter(&stderr, os.Stderr)
		} else {
			cmd.Stderr = &stderr
		}
	default:
		file, err := os.OpenFile(stderrLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("error opening stderr log file: %v", err)
		}
		defer file.Close()
		cmd.Stderr = io.MultiWriter(&stderr, file)
	}

	log.Info.Printf("running command: %q", cmd.String())
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("stderr=%q, err=%v", stderr.String(), err)
	}

	return nil
}
