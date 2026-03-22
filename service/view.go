package service

import "cycle/view"

func (s *Service) QueryView(path string, showSource bool) *view.NodeView {
	return view.GetView().Query(path, showSource)
}
