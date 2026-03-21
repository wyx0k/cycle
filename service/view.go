package service

import "cycle/view"

func (s *Service) QueryView(path string) *view.NodeView {
	return view.GetView().Query(path)
}
