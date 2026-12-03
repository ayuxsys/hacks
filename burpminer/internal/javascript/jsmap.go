package javascript

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/hacks/burpminer/internal/parser"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/fileops"
	"github.com/ayuxsys/hacks/burpminer/internal/utils/urlparser"
)

type javascriptMap struct {
	Sources  []string `json:"sources"`
	Contents []string `json:"sourcesContent"`
}

func (j *Javascript) WriteMap(baseDir string) error {
	suffix := ".js.map"
	for _, itm := range j.Items.Items {
		cleaned, err := urlparser.CleanPath(itm.Path)
		if err != nil {
			log.Println(err)
			continue
		}

		if strings.HasSuffix(cleaned, suffix) {
			data, err := parser.ParseHeaderBody(itm.Response.Data)
			if err != nil {
				continue
			}
			if len(data.Body) == 0 {
				continue
			}
			mapData := ParseJSMap(data.Body)
			if err := writeMapFiles(baseDir, mapData); err != nil {
				return err
			}
		}
	}

	return nil
}

// parses a json bytes to their sources and content
func ParseJSMap(respData []byte) javascriptMap {
	var j javascriptMap
	if err := json.Unmarshal(respData, &j); err != nil {
		log.Fatalf("'ParseJSMap': error marshal %q: %v", string(respData), err)
	}
	return j
}

// caller must ensure the basefolder exists
func writeMapFiles(baseDir string, data javascriptMap) error {
	for i := range data.Sources {
		path := pathJoin(baseDir, data.Sources[i])
		if err := fileops.EnsureFolderExists(filepath.Dir(path)); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(data.Contents[i]), 0644); err != nil {
			return err
		}
	}
	return nil
}

func pathJoin(baseDir, path string) string {
	// Remove scheme, e.g. webpack://
	if strings.Contains(path, "://") {
		path = strings.SplitN(path, "://", 2)[1]
	}

	// Handle paths originating from Windows.
	path = strings.ReplaceAll(path, `\`, "/")

	return filepath.Join(baseDir, safePath(path))
}

func safePath(path string) string {
	parts := strings.Split(path, "/")
	for i := range parts {
		parts[i] = strings.ReplaceAll(parts[i], "..", "double_dot_normalized")
	}
	return strings.Join(parts, "/")
}
