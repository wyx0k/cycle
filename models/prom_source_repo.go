package models

import "time"

// --- PromSource repo ---

func ListPromSources() ([]PromSource, error) {
	var rows []PromSource
	return rows, DB().Find(&rows).Error
}

func GetPromSource(id uint) (*PromSource, error) {
	var row PromSource
	return &row, DB().First(&row, id).Error
}

func CreatePromSource(s *PromSource) error {
	s.LastUpdate = time.Now()
	return DB().Create(s).Error
}

func UpdatePromSource(s *PromSource) error {
	s.LastUpdate = time.Now()
	return DB().Save(s).Error
}

func DeletePromSource(id uint) error {
	return DB().Delete(&PromSource{}, id).Error
}

// --- PromRule repo ---

func ListPromRules() ([]PromRule, error) {
	var rows []PromRule
	return rows, DB().Find(&rows).Error
}

func GetPromRule(id uint) (*PromRule, error) {
	var row PromRule
	return &row, DB().First(&row, id).Error
}

func CreatePromRule(r *PromRule) error {
	r.LastUpdate = time.Now()
	return DB().Create(r).Error
}

func UpdatePromRule(r *PromRule) error {
	r.LastUpdate = time.Now()
	return DB().Save(r).Error
}

func DeletePromRule(id uint) error {
	return DB().Delete(&PromRule{}, id).Error
}
