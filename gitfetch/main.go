package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/must"
	"github.com/joho/godotenv"
)

var (
	defaultCfg = filepath.Join(must.Eval(os.UserConfigDir()), "gitfetch", ".env")
)

func main() {
	envfile := flag.String("e", defaultCfg, "path to the .env file containing your github token")
	flag.Parse()
	if err := godotenv.Load(*envfile); err != nil {
		panic(err)
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		os.Exit(1)
	}
	itms := gitFetch(os.Args[1], token)
	for _, i := range itms {
		if i != "" {
			fmt.Println(i)
		}
	}
}

func gitFetch(url, token string) []string {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		panic(err)
	}
	req.Header.Add("Authorization", fmt.Sprintf("Bearer: %s", token))
	req.Header.Add("Accept", "application/vnd.github.raw")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	return strings.Split(string(body), "\n")
}
