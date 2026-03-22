package service

import (
	"cycle/models"
	"cycle/source/prom"
)

func (s *Service) ListPromSources() ([]models.PromSource, error) {
	return models.ListPromSources()
}

func (s *Service) CreatePromSource(src *models.PromSource) error {
	if err := models.CreatePromSource(src); err != nil {
		return err
	}
	// new source: caller must call StartOne with fkit ctx; notify for any existing manager state
	prom.NotifySourceChanged(src.ID)
	return nil
}

func (s *Service) UpdatePromSource(src *models.PromSource) error {
	if err := models.UpdatePromSource(src); err != nil {
		return err
	}
	prom.NotifySourceChanged(src.ID)
	return nil
}

func (s *Service) DeletePromSource(id uint) error {
	if err := models.DeletePromSource(id); err != nil {
		return err
	}
	prom.NotifySourceChanged(id)
	return nil
}

func (s *Service) ListPromRules() ([]models.PromRule, error) {
	return models.ListPromRules()
}

func (s *Service) CreatePromRule(r *models.PromRule) error {
	if err := models.CreatePromRule(r); err != nil {
		return err
	}
	prom.NotifyRuleChanged()
	return nil
}

func (s *Service) UpdatePromRule(r *models.PromRule) error {
	if err := models.UpdatePromRule(r); err != nil {
		return err
	}
	prom.NotifyRuleChanged()
	return nil
}

func (s *Service) DeletePromRule(id uint) error {
	if err := models.DeletePromRule(id); err != nil {
		return err
	}
	prom.NotifyRuleChanged()
	return nil
}
