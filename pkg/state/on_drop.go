package state

import "fyne.io/fyne/v2"

func (s *AppState) onDrop(
	_ fyne.Position,
	dropped []fyne.URI,
) {
	s.AdHoc.AppendItems(dropped)
}
