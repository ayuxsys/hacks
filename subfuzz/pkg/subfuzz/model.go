package subfuzz

import (
	"github.com/ayuxsys/hacks/subfind/pkg/subfind"
	"gorm.io/gorm"
)

type Model struct {
	gorm.Model
	SubFindID int      `json:"subfind_id"`
	WildCard  string   `gorm:"column:wildcard" json:"wildcard"`
	Domain    string   `json:"domain"`
	Subs      []string `gorm:"serializer:json;type:jsonb"`
	Tag       string

	SubFind subfind.Model `gorm:"foreignKey:SubFindID;references:ID"`
}

func (Model) TableName() string {
	return "subfuzz"
}
