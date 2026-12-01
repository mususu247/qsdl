package qsdl

import (
	"reflect"
	"testing"
)

func TestQActionTrigger(t *testing.T) {
	action := NewQAction("Open")
	action.SetCheckable(true)
	var triggered, toggled []bool
	action.Triggered.Connect(func(checked bool) {
		triggered = append(triggered, checked)
	})
	action.Toggled.Connect(func(checked bool) {
		toggled = append(toggled, checked)
	})

	action.Trigger()
	action.SetEnabled(false)
	action.Trigger()
	action.SetEnabled(true)
	action.Trigger()
	if got, want := triggered, []bool{true, false}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Triggered values = %v, want %v", got, want)
	}
	if got, want := toggled, []bool{true, false}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Toggled values = %v, want %v", got, want)
	}
}

func TestQWindowMenuBarLayout(t *testing.T) {
	window := NewQWindow("test", 320, 200)
	central := NewQLabel("")
	menuBar := NewQMenuBar()
	menuBar.AddMenu("File")
	statusBar := NewQStatusBar()

	window.SetMenuBar(menuBar)
	window.SetCentralWidget(central)
	window.SetStatusBar(statusBar)

	if got, want := menuBar.GetBounds(), (QRect{X: 0, Y: 0, W: 320, H: 28}); got != want {
		t.Fatalf("menu bar bounds = %+v, want %+v", got, want)
	}
	if got, want := central.GetBounds(), (QRect{X: 0, Y: 28, W: 320, H: 148}); got != want {
		t.Fatalf("central widget bounds = %+v, want %+v", got, want)
	}
	if got, want := statusBar.GetBounds(), (QRect{X: 0, Y: 176, W: 320, H: 24}); got != want {
		t.Fatalf("status bar bounds = %+v, want %+v", got, want)
	}
}
