package pgpipe

import (
	"gorm.io/gorm"
)

type PGPipe struct {
	Table  string
	Column string
}

func (p PGPipe) Count(db *gorm.DB) (count int64, err error) {
	err = db.Table(p.Table).Count(&count).Error
	return
}

func (p PGPipe) FetchAll(db *gorm.DB) ([]string, error) {
	var result []string
	err := db.Table(p.Table).Pluck(p.Column, &result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}
