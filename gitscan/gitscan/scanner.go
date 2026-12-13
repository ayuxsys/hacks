package gitscan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/ayuxsys/pkg/shell"
)

func Scan(dir string) ScannerOut {
	var out ScannerOut
	if IsGoProj(dir) {
		out.ProjectType = GoLangProj
		goVChk, err := GoVulnCheck(dir)
		if err != nil {
			log.Err.Printf("'GoVulnCheck': %v", err)
		}
		out.GoVulnCheckOut = goVChk
	}

	return out
}

// runs govulncheck on a folder
func GoVulnCheck(dir string) (GoVulnCheckOut, error) {
	var stderr bytes.Buffer
	var stdout bytes.Buffer

	shell := &shell.Shell{Name: "govulncheck", Stdout: &stdout, Stderr: &stderr}

	if err := shell.Execute(filepath.Join(dir, "...")); err != nil {
		return GoVulnCheckOut{}, fmt.Errorf("%w: %v", err, stderr.String())
	}

	var out GoVulnCheckOut
	must.Panic(json.Unmarshal(stdout.Bytes(), &out))

	return out, nil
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
