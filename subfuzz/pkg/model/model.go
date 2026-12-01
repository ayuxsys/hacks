package model

import "gorm.io/gorm"

type SubFuzz struct {
	gorm.Model
	Domain string `gorm:"column:domain"`
	Subs   string // seperated by newline ("\n")
	Tag    string
}

func (SubFuzz) TableName() string {
	return "subfuzz"
}
