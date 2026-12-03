package json

import (
	"encoding/json"
	"fmt"

	"github.com/ayuxsys/hacks/burpminer/internal/log"
	"github.com/ayuxsys/hacks/burpminer/internal/parser"
)

type Json struct {
	itms []parser.Item
}

func New(itms []parser.Item) Json {
	return Json{
		itms: itms,
	}
}

func (w Json) PrintKeys() {
	for _, itm := range w.itms {
		reqData, err := parser.ParseHeaderBody(itm.Request.Data)
		if err != nil {
			log.Error.Print(err)
			continue
		}

		if reqData.Header.Get("Content-Type") == "application/json" {
			if len(reqData.Body) == 0 {
				continue
			}

			var reqJson any
			if err := json.Unmarshal(reqData.Body, &reqJson); err != nil {
				log.Error.Fatalf("error unmarshall %q: %v", string(reqData.Body), err)
			}
			printJsonKeys(reqJson)
		}

		resData, err := parser.ParseHeaderBody(itm.Response.Data)
		if err != nil {
			log.Error.Print(err)
			continue
		}

		if resData.Header.Get("Content-Type") == "application/json" {
			if len(resData.Body) == 0 {
				continue
			}

			var respJson any
			if err := json.Unmarshal(resData.Body, &respJson); err != nil {
				log.Error.Fatalf("error unmarshall %q: %v", string(resData.Body), err)
			}
			printJsonKeys(respJson)
		}

	}
}

func printJsonKeys(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, v := range x {
			fmt.Println(k)
			printJsonKeys(v)
		}
	case []any:
		for _, v := range x {
			printJsonKeys(v)
		}
	}
}
