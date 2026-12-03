package html

import (
	"crypto/rand"
	"os"
	"path/filepath"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
	"github.com/ayuxsys/hacks/burpminer/internal/prettier"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/fileops"
)

type Html struct {
	Items parser.Items
}

func New(items parser.Items) *Html {
	return &Html{
		Items: items,
	}
}

func (h *Html) Write(folder string) {
	if err := fileops.EnsureFolderExists(folder); err != nil {
		panic(err)
	}
	for _, itm := range h.Items.Items {
		// todo: not required anymore try and fallback to random string as filename when error
		// path, err := urlparser.CleanPath(itm.Path)
		// if err != nil {
		// 	log.Warn.Printf("skipped url %q due to errors: %v", itm.URL, err)
		// 	continue
		// }
		data, err := parser.ParseHeaderBody(itm.Response.Data)
		if err != nil {
			log.Error.Print(err)
			continue
		}

		if data.Header.Get("Content-Type") == "text/html" {
			prettified, err := prettier.PfHTML(data.Body)
			if err != nil {
				panic(err)
			}
			if err := os.WriteFile(
				filepath.Join(folder, rand.Text()+".html"),
				prettified,
				0644,
			); err != nil {
				panic(err)
			}
		}
	}
}
