package uidevice

import "github.com/torbenschinke/eventprint/app/photo"

// OpenStudio legt Fotos ins Druck-Studio und öffnet es, wie es die
// Mediathek mit „Weiter zum Drucken“ tut.
func (a *App) OpenStudio(ids ...photo.ID) {
	a.studio = append([]photo.ID(nil), ids...)
	a.st.selection.Set(a.st.selection.Get() + 1)
	a.open(appStudio)
}
