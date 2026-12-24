package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		rawURL := scanner.Text()
		u, err := DecodeURL(rawURL)
		if err != nil {
			fmt.Fprint(os.Stderr, "error parse ", rawURL)
			continue
		}
		fmt.Println(u)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

func DecodeURL(raw string) (string, error) {
	for {
		decoded, err := url.QueryUnescape(raw)
		if err != nil {
			return "", err
		}

		if decoded == raw {
			return raw, nil
		}

		raw = decoded
	}
}
