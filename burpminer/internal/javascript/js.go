package javascript

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
	"github.com/ayuxsys/hacks/burpminer/internal/prettier"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/fileops"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/urlparser"
)

type Javascript struct {
	Items parser.Items
}

func New(items parser.Items) *Javascript {
	return &Javascript{
		Items: items,
	}
}

func (j *Javascript) Write(folder string, webcrack bool) error {
	if err := fileops.EnsureFolderExists(folder); err != nil {
		return err
	}
	suffix := ".js"
	for _, i := range j.Items.Items {
		cleanedPath, err := urlparser.CleanPath(i.Path)
		if err != nil {
			log.Warn.Printf("skipping url=%q: %v", i.URL, err)
			continue
		}
		if strings.HasSuffix(cleanedPath, suffix) {
			data, err := parser.ParseHeaderBody(i.Response.Data)
			if err != nil {
				return err
			}
			prettified, err := prettier.PfJS(data.Body, webcrack)
			if err != nil {
				log.Error.Printf("error prettify %q: %v", i.URL, err)
				continue
			}

			name := filepath.Join(folder, fileops.EscapeIllegalChar(cleanedPath))
			if err := os.WriteFile(name, prettified, 0644); err != nil {
				return err
			}
		}
	}
	return nil
}

// prints the URLs
func (j *Javascript) PrintRawURLs() {
	suffix := ".js"
	for _, i := range j.Items.Items {
		matches, err := urlparser.PathEndsWith(i.Path, suffix)
		if err != nil {
			log.Warn.Printf("skipping url=%q, suffix=%q: %v", i.URL, suffix, err)
			continue
		}
		if matches {
			fmt.Println(i.URL)
		}
	}
}
