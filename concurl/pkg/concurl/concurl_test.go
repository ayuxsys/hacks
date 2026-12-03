package concurl

import (
	"io"
	"net/http"
	"testing"
)

var testClient = &Client{
	Timeout: 10,
	Header:  http.Header{},
}

func TestGet(t *testing.T) {
	resp, err := testClient.Get("https://github.com")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	t.Log(resp)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(body))
}
