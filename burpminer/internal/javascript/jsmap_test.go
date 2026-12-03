package javascript

import (
	"os"
	"testing"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
)

func TestWriteJSMap(t *testing.T) {
	parsed := ParseJSMap(mockJSONJSMap)
	os.Mkdir("./testdata", 0744)
	if err := writeMapFiles("./testdata", parsed); err != nil {
		log.Error.Fatal(err)
	}
}

func TestParseJSMap(t *testing.T) {
	parsed := ParseJSMap(mockJSONJSMap)
	for i := range parsed.Sources {
		t.Log(parsed.Sources[i])
		t.Log(parsed.Contents[i])
	}
}

func TestPathJoin(t *testing.T) {
	input := []string{
		"webpack://../node_modules/src/file.js",
	}

	for _, i := range input {
		t.Log(pathJoin("example", i))
	}
}
