package main

import (
	"os"
	"strings"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/request"
)

// setupResolver fetches and write a list of resolvers to the provided path
func setupResolver(url string) error {
	if url == "" {
		return nil
	}
	return os.WriteFile(resolversFile, fetchLatestResolver(url), 0644)
}

// fetchLatestResolver fetches a list of resolver from 'resolversURL' (resolvres must be seperated by newline)
func fetchLatestResolver(url string) []byte {
	resp, err := request.SimpleGet(url)
	if err != nil {
		log.Err.Fatalf("error while fetching resolvers url: %v", err)
	}
	log.OK.Printf("fetched %d resolvers from %q", len(strings.Split(string(resp), "\n")), url)
	return resp
}
