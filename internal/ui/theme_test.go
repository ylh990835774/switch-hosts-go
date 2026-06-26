package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestThemeCrash(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(ModernTheme{})
	win := a.NewWindow("test")
	_ = win
}
