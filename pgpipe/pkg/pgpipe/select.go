package pgpipe

import (
	"fmt"

	"gorm.io/gorm"
)

type PGPipe struct {
	*gorm.DB
	Table  string
	Column string
}

func (p PGPipe) SelectByForgeinKey(id int) ([]string, error) {
	var res []string
	err := p.DB.Table(p.Table).Where("fid = ?", id).Pluck(p.Column, &res).Error
	return res, err
}

func (p PGPipe) SelectByID(id int) (data map[string]any, err error) {
	err = p.DB.Table(p.Table).Where("id = ?", id).Find(&data).Error
	return
}

func (p PGPipe) MaxForgeinKeyCount() (count int, err error) {
	sql := fmt.Sprintf("SELECT COALESCE(MAX(fid), 0) FROM %s", p.Table)
	err = p.DB.Raw(sql).Scan(&count).Error
	return
}

func (p PGPipe) Count() (count int64, err error) {
	err = p.DB.Table(p.Table).Count(&count).Error
	return
}

func (p PGPipe) SelectAll() ([]map[string]any, error) {
	var result []map[string]any

	err := p.DB.Table(p.Table).Find(&result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}
