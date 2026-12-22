package main

import (
	"strings"
)

func normalizeWC(wc string) string {
	wc = cleanWC(wc)

	parts := strings.Split(wc, ".")

	if len(parts) < 2 {
		return wc
	}

	tld := parts[len(parts)-1]

	// shrug: this domain contains tld as wildcard can't be used with passive enumeration sources skip
	if tld == "*" {
		return wc
	}

	sld := parts[len(parts)-2]

	// *example.com => example.com, developer*example.com => example.com
	if strings.Contains(sld, "*") {
		// example*.com will be .com tf to do??
		if strings.HasSuffix(sld, "*") {
			return wc
		}
		pos := strings.LastIndex(sld, "*")
		return sld[pos+1:] + "." + tld
	}

	// return original string if no * present
	if !strings.Contains(wc, "*") {
		return wc
	}
	return normalize(wc) // todo
}

func normalize(w string) string {
	// staging-uat.*.example.com => example.com
	// staging-*.uat.*.example.com => example.com (do the filtering later)
	pos := strings.LastIndex(w, "*")
	// return everything after and including the last asterisk position
	return strings.Join(strings.Split(w[pos+1:], ".")[1:], ".")
}

// // isWildCardTLD returns true if the domains tld is *
// func isWildCardTLD(domainParts []string) bool {
// 	tld := domainParts[len(domainParts)-1]
// 	if tld == "*" {
// 		return true
// 	}
// 	return false
// }

// cleanWC cleans the wildcard path and http prefix if present
func cleanWC(s string) string {
	s = trimHttpPrefix(s)
	return trimPath(s)
}

func trimPath(s string) string {
	st, _, _ := strings.Cut(s, "/")
	return st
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
