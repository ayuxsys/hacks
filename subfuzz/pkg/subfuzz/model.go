package subfuzz

import "gorm.io/gorm"

type Model struct {
	gorm.Model
	WildCard string   `gorm:"column:wildcard"`
	Domain   string   `gorm:"column:domain"`
	Subs     []string `gorm:"serializer:json;type:jsonb" json:"subs"`
	Tag      string
}

func (Model) TableName() string {
	return "subfuzz"
}
