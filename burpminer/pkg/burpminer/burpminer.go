package burpminer

import (
	"fmt"
	"os"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
)

type BurpMiner struct {
	Items parser.Items
}

func New(xmlPath string) *BurpMiner {
	if xmlPath == "" {
		log.Error.Fatal("xml path is required")
	}
	data, err := os.ReadFile(xmlPath)
	if err != nil {
		panic(err)
	}
	itms, err := parser.Decode(data)
	if err != nil {
		panic(err)
	}
	return &BurpMiner{
		Items: itms,
	}
}

func (b *BurpMiner) PrintURLAndMethods(out Output) {
	for _, itm := range b.Items.Items {
		switch out {
		case PrettyOutput:
			fmt.Println(itm.Method, itm.URL)
		case JsonlOutput:
			json := fmt.Sprintf(`{"method":"%s", "url":"%s"}`, itm.Method, itm.URL)
			fmt.Println(json)
		}
	}
}
