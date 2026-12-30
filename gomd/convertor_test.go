package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConvertMarkdownToHTML(t *testing.T) {
	markdown := []byte(`
	# hello world
		- hello world!!
	`)

	html, err := convertMarkdownToHTML(markdown)
	require.NoError(t, err)
	fmt.Println(string(html))
}
