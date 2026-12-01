package qsdl

import (
	"reflect"
	"testing"
)

func TestQApplicationSetDarkMode(t *testing.T) {
	previousApp := qAppInstance
	defer func() {
		qAppInstance = previousApp
	}()

	app := &QApplication{}
	qAppInstance = app
	var changes []bool
	app.DarkModeChanged.Connect(func(enabled bool) {
		changes = append(changes, enabled)
	})

	app.SetDarkMode(true)
	if !app.IsDarkMode() || currentPalette().surface != darkPalette.surface {
		t.Fatal("dark mode did not select the dark palette")
	}
	app.SetDarkMode(true)
	app.SetDarkMode(false)
	if app.IsDarkMode() || currentPalette().surface != lightPalette.surface {
		t.Fatal("disabling dark mode did not restore the light palette")
	}
	if want := []bool{true, false}; !reflect.DeepEqual(changes, want) {
		t.Fatalf("DarkModeChanged values = %v, want %v", changes, want)
	}
}
