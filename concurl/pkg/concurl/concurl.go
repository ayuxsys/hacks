package concurl

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
)

type Client struct {
	// Total timeout for request in seconds (0 = no timeout)
	Timeout uint64
	// Http Headers to send
	Header http.Header
}

func (c *Client) Get(url string) (*http.Response, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.Command("curl-impersonate", append(c.assembleCurlArgs(), url)...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("stderr=%q, err=%v", stderr.String(), err)
	}

	resp, err := http.ReadResponse(bufio.NewReader(&stdout), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	return resp, nil
}

func (c *Client) assembleCurlArgs() []string {
	var args []string

	if c.Header != nil {
		for h, values := range c.Header {
			for _, v := range values {
				args = append(args, "-H", fmt.Sprintf("%s: %s", h, v))
			}
		}
	}

	args = append(args, "-m", strconv.FormatUint(c.Timeout, 10), "-i", "--http1.1", "--raw")

	return args
}
