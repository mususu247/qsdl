package qsdl

import (
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
)

func TestQStatusBarBackgroundColor(t *testing.T) {
	statusBar := NewQStatusBar()
	statusBar.SetBackgroundColor(65, 105, 225, 255)
	if !statusBar.hasBackgroundColor || statusBar.backgroundColor != (sdl.Color{R: 65, G: 105, B: 225, A: 255}) {
		t.Fatal("SetBackgroundColor did not store the requested color")
	}
	if got, want := statusBarTextColor(statusBar.backgroundColor), (sdl.Color{R: 255, G: 255, B: 255, A: 255}); got != want {
		t.Fatalf("text color for Royal Blue = %+v, want %+v", got, want)
	}

	statusBar.ClearBackgroundColor()
	if statusBar.hasBackgroundColor {
		t.Fatal("ClearBackgroundColor did not restore theme background")
	}
}

func TestQBaseWidgetTextColor(t *testing.T) {
	statusBar := NewQStatusBar()
	statusBar.SetTextColor(12, 34, 56, 78)
	if !statusBar.hasTextColor || statusBar.textColor != (sdl.Color{R: 12, G: 34, B: 56, A: 78}) {
		t.Fatal("SetTextColor did not store the requested color")
	}

	statusBar.ClearTextColor()
	if statusBar.hasTextColor {
		t.Fatal("ClearTextColor did not restore the theme text color")
	}
}
