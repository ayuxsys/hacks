package gitscan

import "encoding/json"

type ScannerOut struct {
	ProjectType    `json:"proj"`
	GoVulnCheckOut `json:"govulncheck"`
}

type ProjectType int

const (
	GoLangProj ProjectType = iota + 1
)

func (p ProjectType) String() string {
	switch p {
	case GoLangProj:
		return "go"
	default:
		return ""
	}
}

func (p ProjectType) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

type GoVulnCheckOut struct {
	Runs []Run `json:"runs"`
}

type Run struct {
	Results []Result `json:"results"`
}

type Result struct {
	Level   string `json:"level"`
	Message struct {
		Text string `json:"text"`
	} `json:"message"`
}
