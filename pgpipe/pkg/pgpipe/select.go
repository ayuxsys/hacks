package pgpipe

import (
	"github.com/ayuxsys/hacks/pgpipe/pkg/config"
	"gorm.io/gorm"
)

type PGPipe struct {
	*gorm.DB
	config.Config
}

func (p PGPipe) SelectByForgeinKey(id int) (resp map[string]any, err error) {
	err = p.DB.Table(p.Schema.Table).
		Where(p.ForeignKeyColumn+" = ?", id).
		Find(&resp).Error

	return
}

func (p PGPipe) Count() (count int64, err error) {
	err = p.DB.Table(p.Schema.Table).Count(&count).Error
	return
}

func (p PGPipe) SelectAll() (resp []map[string]any, err error) {
	err = p.DB.Table(p.Schema.Table).
		Find(&resp).Error

	return
}
