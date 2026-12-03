package json

import (
	"crypto/rand"
	"os"
	"path/filepath"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/fileops"
)

func (j Json) WriteRequest(folder string) error {
	if err := fileops.EnsureFolderExists(folder); err != nil {
		return err
	}
	for _, i := range j.itms {
		data, err := parser.ParseHeaderBody(i.Request.Data)
		if err != nil {
			log.Error.Print(err)
			continue
		}

		if data.Header.Get("Content-Type") == "application/json" {
			name := filepath.Join(folder, rand.Text())
			if err := os.WriteFile(name, i.Request.Data, 0644); err != nil {
				return err
			}
		}
	}
	return nil
}

func (j Json) WriteResponse(folder string) error {
	if err := fileops.EnsureFolderExists(folder); err != nil {
		return err
	}
	for _, i := range j.itms {
		data, err := parser.ParseHeaderBody(i.Response.Data)
		if err != nil {
			log.Error.Print(err)
			continue
		}

		if data.Header.Get("Content-Type") == "application/json" {
			name := filepath.Join(folder, rand.Text())
			if err := os.WriteFile(name, i.Response.Data, 0644); err != nil {
				return err
			}
		}
	}
	return nil
}
