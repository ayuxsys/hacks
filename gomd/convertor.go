package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"text/template"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

var (
	//go:embed gh-template.html
	ghTemplateHTML string

	//go:embed marked-template.html
	markedTemplateHTML string

	ghPageTemplate *template.Template

	markedPageTemplate *template.Template
)

func init() {
	ghPageTemplate = must.Eval(template.New("gh-page").Parse(ghTemplateHTML))
	markedPageTemplate = must.Eval(template.New("marked-page").Parse(markedTemplateHTML))
}

// convertMarkdownToHTML converts Markdown content into HTML.
//
// When Marked is disabled, it first attempts to convert Markdown using the
// GitHub API. If the GitHub API conversion fails, the error is logged and
// the function falls back to the Marked-based converter.
//
// Returns the converted HTML content and any conversion error.
func convertMarkdownToHTML(md []byte) (html []byte, err error) {
	if !useMarked {
		html, err = ghConvertMarkdownToHTML(md)
		if err == nil {
			return
		}

		log.Warn.Printf("failed to convert markdown to html with github api: %v", err)
		log.Info.Println("falling back to marked")
	}

	html, err = markedConvertMarkdownToHTML(md)
	return
}

// markedConvertMarkdownToHTML uses Marked to parse Markdown into HTML
// The template uses Starry Night to provide syntax highlighting for code blocks
//
// https://github.com/markedjs/marked
// https://github.com/wooorm/starry-night
func markedConvertMarkdownToHTML(md []byte) ([]byte, error) {
	cmd := exec.Command("marked")
	cmd.Stdin = bytes.NewReader(md)

	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("marked executable not found in PATH; is it installed? (install with: npm install -g marked)")
		}
		return nil, fmt.Errorf("%w: stderr=%q", err, stderr.String())
	}

	html := stdout.String()

	var buff bytes.Buffer
	err := markedPageTemplate.Execute(&buff, struct{ Markdown string }{html})

	return buff.Bytes(), err
}

// ghConvertMarkdownToHTML converts the provided markdown data to html using github markdown API
// and returns the resulting html data
//
// https://docs.github.com/en/rest/markdown/markdown
func ghConvertMarkdownToHTML(md []byte) ([]byte, error) {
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
	err = ghPageTemplate.Execute(&buff, struct{ Markdown string }{Markdown: string(body)})

	return buff.Bytes(), err
}
