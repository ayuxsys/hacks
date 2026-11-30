package model

import "gorm.io/gorm"

type SubFuzz struct {
	gorm.Model
	DomainID int    `gorm:"column:domain_id"`
	Subs     string // seperated by newline ("\n")
	Tag      string
}
