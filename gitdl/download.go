package main

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/ayuxsys/pkg/must"
	"github.com/charmbracelet/bubbles/progress"
)

type ProgressReader struct {
	Reader     io.Reader
	Total      int64
	Downloaded int64
	Progress   progress.Model
}

func (p *ProgressReader) Read(b []byte) (int, error) {
	n, err := p.Reader.Read(b)
	p.Downloaded += int64(n)

	if p.Total > 0 {
		fmt.Printf("\r%s",
			p.Progress.ViewAs(float64(p.Downloaded)/float64(p.Total)))
	}

	return n, err
}

func Download(rawURL string, cfg Config, path string) error {
	token := cfg.Token
	req := must.Eval(http.NewRequest(http.MethodGet, rawURL, nil))

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	switch parsed.Host {
	case "codeberg.org":
		req.Header = http.Header{"Authorization": []string{"token " + token.Codeberg}}
	case "github.com":
		req.Header = http.Header{"Authorization": []string{"Bearer " + token.Github}}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-zero status code: %d", resp.StatusCode)
	}

	if path == "" {
		path = getFilename(resp)
	}

	pr := &ProgressReader{
		Reader:   resp.Body,
		Total:    resp.ContentLength,
		Progress: progress.New(progress.WithDefaultGradient()),
	}

	file := must.Eval(os.Create(path))
	defer file.Close()

	fmt.Fprintf(os.Stderr, "\nDownloading %q\n\n", filepath.Base(path))
	_, err = io.Copy(file, pr)
	return err
}

func getFilename(resp *http.Response) string {
	disposition := resp.Header.Get("Content-Disposition")

	_, params, err := mime.ParseMediaType(disposition)
	if err == nil {
		if filename := params["filename"]; filename != "" {
			return filename
		}
	}

	return ""
}
