package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/spf13/pflag"
	"github.com/tidwall/gjson"
)

var (
	timeout   = 10
	threads   = 5
	recursion = 1
	token     = os.Getenv("GH_TOKEN")
	patterns  string
)

func init() {
	pflag.IntVarP(&threads, "threads", "c", threads, "max number of concurrent requests to send")
	pflag.StringVarP(&token, "token", "t", token, "github token to use while sending requests")
	pflag.StringVarP(&patterns, "patterns", "p", patterns, "comma seperated patterns to search for (go.mod,package.json)")
	pflag.Parse()

	http.DefaultClient.Timeout = time.Duration(timeout) * time.Second
	log.Debug.SetOutput(io.Discard)
}

func main() {
	fi := must.Eval(os.Stdin.Stat())
	if fi.Mode()&os.ModeCharDevice != 0 {
		return
	}

	var urls []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		urls = append(urls, scanner.Text())
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, threads)
	wg.Add(len(urls))

	for _, u := range urls {
		sem <- struct{}{}

		go func(url string) {
			markDone := func() {
				<-sem
				wg.Done()
			}
			defer markDone()
			if err := ghpFind(url); err != nil {
				log.Err.Printf("url=%q, err: %v", url, err)
			}
		}(u)
	}

	wg.Wait()

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

func ghpFind(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("error while parsing url: %q", rawURL)
	}

	path := strings.Split(u.Path, "/")
	if len(path) < 3 {
		return fmt.Errorf("invalid URL path expected org and repo: %q", rawURL)
	}
	org, repo := path[1], path[2]

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/git/trees/HEAD?recursive=%d", org, repo, recursion)

	req := must.Eval(http.NewRequest(http.MethodGet, apiURL, nil))

	if token != "" {
		req.Header = http.Header{"Authorization": []string{"Bearer " + token}}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error while reading body: %v", err)
	}
	body := string(data)
	log.Debug.Printf("url: %q\n%s\n", apiURL, body)

	for _, itm := range gjson.Get(body, "tree.#.path").Array() {
		path := itm.String()
		for pattern := range strings.SplitSeq(patterns, ",") {
			if strings.Contains(path, pattern) {
				fmt.Println(rawURL)
				fmt.Fprintln(os.Stderr, "- "+path)
			}
		}
	}

	return nil
}
