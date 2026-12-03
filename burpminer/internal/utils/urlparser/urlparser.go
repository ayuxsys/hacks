package urlparser

import (
	"net/url"
	"strings"

	"github.com/ayuxsys/hacks/burpminer/internal/utils"
)

// returns true if path ends with suffix
func PathEndsWith(rawPath string, suffix string) (bool, error) {
	cleaned, err := CleanPath(rawPath)
	if err != nil {
		return false, utils.WrapError(err, "CleanPath")
	}
	return strings.HasSuffix(cleaned, suffix), nil
}

// removes query params from a rawPath
func CleanPath(rawPath string) (string, error) {
	parsed, err := url.Parse(rawPath)
	if err != nil {
		return "", utils.WrapError(err, "url.Parse")
	}
	parsed.RawQuery = ""
	return parsed.String(), nil
}
