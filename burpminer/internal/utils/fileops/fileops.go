package fileops

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
)

func EscapeIllegalChar(path string) string {
	return strings.ReplaceAll(path, "/", "_")
}

func FileToSlice(file *os.File) ([]string, error) {
	var slice []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		slice = append(slice, scanner.Text())
	}
	return nil, scanner.Err()
}

func EnsureFolderExists(path string) error {
	f, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			log.Info.Printf("created folder %q", path)
		} else {
			return err
		}
	} else if !f.Mode().IsDir() {
		return fmt.Errorf("%q already exists and is not a directory", path)
	}
	return nil
}
