package json

import (
	"encoding/json"
	"testing"
)

var mockJson = []byte(`
	{
		"name": "John",
		"age": 30,
		"address": {
			"city": "Delhi",
			"zip": 110001
		},
		"phones": [
			{"type": "mobile", "number": "123"}
		]
	}
`)

func TestPrintJsonKeys(t *testing.T) {
	var v any

	if err := json.Unmarshal(mockJson, &v); err != nil {
		t.Fatal(err)
	}

	printJsonKeys(v)
}
