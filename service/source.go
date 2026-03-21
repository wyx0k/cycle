package service

import "cycle/view"

func (s *Service) UpdateSourceData(path, source string, data any, temp bool) {
	view.GetView().Upsert(path, source, data, temp)
}

func (s *Service) DeleteSourceData(path, source string) {
	view.GetView().Del(path, source)
}
