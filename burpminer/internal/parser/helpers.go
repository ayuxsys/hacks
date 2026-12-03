package parser

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
)

type httpData struct {
	Header http.Header
	Body   []byte
}

func ParseHeaderBody(data []byte) (httpData, error) {
	parts := bytes.SplitN(data, []byte("\r\n\r\n"), 2)
	if len(parts) != 2 {
		return httpData{}, fmt.Errorf("'ParseHeaderBody': invalid data to parse: %s", string(data))
	}

	return httpData{
		Header: bytesToHttpHeader(parts[0]),
		Body:   parts[1],
	}, nil
}

func bytesToHttpHeader(data []byte) http.Header {
	header := http.Header{}

	for i, pair := range strings.Split(string(data), "\r\n") {
		if i == 0 || pair == "" {
			continue // skip first value as status line (e.g. HTTP/1.1 200 OK) or if end of headers reached
		}
		parts := strings.SplitN(pair, ": ", 2)
		header.Add(parts[0], parts[1])
	}

	return header
}
