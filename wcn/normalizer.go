package main

import (
	"strings"
)

func normalizeWC(wc string) string {
	wc = cleanWC(wc)
	// shrug: this domain contains tld as wildcard can't be used with passive enumeration sources skip
	if isWildCardTLD(wc) {
		return ""
	}
	// return original string if no * present
	if !strings.Contains(wc, "*") {
		return wc
	}
	return normalize(wc) // todo
}

func normalize(w string) string {
	// *.example.com => example.com
	if strings.HasPrefix(w, "*.") {
		return strings.Replace(w, "*.", "", 1)
	}
	// *example.com => example.com
	if strings.HasPrefix(w, "*") {
		return strings.Replace(w, "*", "", 1)
	}

	// staging-uat.*.example.com => example.com
	// staging-*.uat.*.example.com => example.com (do the filtering later)
	pos := strings.LastIndex(w, "*")
	return strings.Join(strings.Split(w[pos+1:], ".")[1:], ".")
}

// isWildCardTLD returns true if the domains tld is *
func isWildCardTLD(w string) bool {
	parts := strings.Split(w, ".")
	tld := parts[len(parts)-1]
	if tld == "*" {
		return true
	}
	return false
}

// cleanWC removes suffix "/" if present otherwise same string is returned
func cleanWC(s string) string {
	s, _ = strings.CutSuffix(s, "/")
	return trimHttpPrefix(s)
}

// trimHttpPrefix cuts 'http://' or 'https://' prefix from a string if present
// otherwise the same string is returned back
func trimHttpPrefix(s string) string {
	if st, found := strings.CutPrefix(s, "http://"); found {
		return st
	}
	if st, found := strings.CutPrefix(s, "https://"); found {
		return st
	}
	return s
}
