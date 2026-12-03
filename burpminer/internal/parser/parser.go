package parser

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"

	"github.com/ayuxsys/hacks/burpminer/internal/utils"
)

func Decode(data []byte) (Items, error) {
	var items Items
	decoder := xml.NewDecoder(bytes.NewReader(data))
	err := decoder.Decode(&items)
	items.normalize()
	return items, err
}

func (i *Items) normalize() {
	for index := range i.Items {
		req := &i.Items[index].Request
		resp := &i.Items[index].Response

		if req.Base64 {
			decoded := make([]byte, base64.StdEncoding.DecodedLen(len(req.Data)))
			n := utils.Must(
				base64.StdEncoding.Decode(decoded, req.Data),
			)
			req.Data = decoded[:n]
		}

		if resp.Base64 {
			decoded := make([]byte, base64.StdEncoding.DecodedLen(len(resp.Data)))
			n := utils.Must(
				base64.StdEncoding.Decode(decoded, resp.Data),
			)
			resp.Data = decoded[:n]
		}
	}
}
