package main

import (
	"encoding/json"
	"fmt"

	"githb.com/ayuxsys/hacks/gitscan/gitscan"
	"github.com/ayuxsys/pkg/must"
)

func main() {
	c := &cmdi{}
	c.parseFlags()

	if c.dir != "" {
		out := gitscan.Scan(c.dir)
		if c.output.json {
			data := must.Eval(json.Marshal(out))
			fmt.Println(string(data))
		}
	}
}
