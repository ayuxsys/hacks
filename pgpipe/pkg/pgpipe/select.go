package pgpipe

import (
	"gorm.io/gorm"
)

func (c Schema) SelectByForgeinKey(db *gorm.DB, id int) (resp map[string]any, err error) {
	err = db.Table(c.Table).
		Where(c.ForeignKeyColumn+" = ?", id).
		Find(&resp).Error

	return
}

func (c Schema) Count(db *gorm.DB) (resp map[string]any, err error) {
	var itms int64
	err = db.Table(c.Table).Count(&itms).Error

	resp = map[string]any{
		"count": itms,
	}

	return
}

func (c Schema) SelectAll(db *gorm.DB) (resp []map[string]any, err error) {
	err = db.Table(c.Table).
		Find(&resp).Error

	return
}
