package model

type SubFind struct {
	ID     int
	Domain string   `json:"domain"`
	Subs   []string `gorm:"serializer:json;type:jsonb" json:"subs"`
	Tag    string   `json:"tag"`
}

func (SubFind) TableName() string {
	return "subfinder"
}
