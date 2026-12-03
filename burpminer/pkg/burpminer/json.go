package burpminer

import (
	"fmt"

	"github.com/ayuxsys/hacks/burpminer/internal/json"
	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
)

func (b *BurpMiner) PrintJsonURLs(out Output) {
	for _, itm := range b.Items.Items {
		j, err := isJson(itm.Response.Data)
		if err != nil {
			// fallback to request
			j, err = isJson(itm.Request.Data)
			if err != nil {
				log.Error.Print(err)
				return
			}
		}

		if !j {
			continue
		}

		switch out {
		case PrettyOutput:
			fmt.Println(itm.Method, itm.URL)
		case JsonlOutput:
			fmt.Printf(`{"method":"%s", "url":"%s"}`+"\n", itm.Method, itm.URL)
		}
	}
}

func isJson(data []byte) (bool, error) {
	d, err := parser.ParseHeaderBody(data)
	if err != nil {
		return false, err
	}

	return d.Header.Get("Content-Type") == "application/json", nil
}

func (b *BurpMiner) PrintJsonKeys() {
	json.New(b.Items.Items).PrintKeys()
}

func (b *BurpMiner) WriteRequestJson(folder string) error {
	return json.New(b.Items.Items).WriteRequest(folder)
}

func (b *BurpMiner) WriteResponseJson(folder string) error {
	return json.New(b.Items.Items).WriteResponse(folder)
}
