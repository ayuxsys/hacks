package config

type Config struct {
	Schema `json:"schema"`
}

type Schema struct {
	Table            string `json:"table"`
	Column           string `json:"column"`
	ForeignKeyColumn string `json:"foreign_key"`
}
