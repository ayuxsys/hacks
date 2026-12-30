package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"text/template"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

var (
	//go:embed template.html
	templateHTML string

	pageTemplate *template.Template
)

func init() {
	pageTemplate = must.Eval(template.New("page").Parse(templateHTML))
}

// convertMarkdownToHTML converts the provided markdown data to html and returns the resulting html data
func convertMarkdownToHTML(md []byte) ([]byte, error) {
	reqData := must.Eval(
		json.Marshal(map[string]string{
			"text": string(md),
		}))

	req := must.Eval(http.NewRequest(http.MethodPost, "https://api.github.com/markdown", bytes.NewReader(reqData)))

	if ghToken := os.Getenv("GH_TOKEN"); ghToken != "" {
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", ghToken))
	} else {
		log.Warn.Println("No GitHub token configured. API rate limit is restricted to 60 requests/hour. Set GITHUB_TOKEN in .env or pass directly to increase the limit. See: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var buff bytes.Buffer

	err = pageTemplate.Execute(&buff, struct{ Markdown string }{Markdown: string(body)})

	return buff.Bytes(), err
}
