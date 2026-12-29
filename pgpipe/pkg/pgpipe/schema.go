package pgpipe

import (
	"encoding/json"
	"fmt"
	"os"
)

type Schema struct {
	Table            string `json:"table"`
	Column           string `json:"column"`
	ForeignKeyColumn string `json:"foreign_key"`
}

func WriteMockSchema(path string) {
	data, err := json.Marshal(Schema{})
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}
}

func LoadSchema(path string) Schema {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var s Schema
	if err := json.Unmarshal(data, &s); err != nil {
		panic(err)
	}

	return s
}

func (s Schema) Validate() error {
	emptyError := func(ctx string) error {
		return fmt.Errorf("empty %s name", ctx)
	}

	switch {
	case s.Table == "":
		return emptyError("table")
	case s.Column == "":
		return emptyError("column")
	case s.ForeignKeyColumn == "":
		return emptyError("forgein key column")
	}

	return nil
}
