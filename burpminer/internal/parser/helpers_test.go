package parser

import (
	"testing"
)

func TestParseHeaders(t *testing.T) {
	input := []byte("HTTP/1.1 200 OK\r\nContent-Type: application/json")
	headers := bytesToHttpHeader(input)
	t.Log(headers)
}
