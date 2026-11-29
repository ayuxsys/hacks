package main

type Model struct {
	ID     int
	Domain string   `json:"domain"`
	Subs   []string `gorm:"serializer:json" json:"subs"`
	Tag    string   `json:"tag"`
}

func (Model) TableName() string {
	return "subfinder"
}
