package qsdl

import (
	"fmt"
	"sync"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/bin/binttf"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type QSignal[T any] struct {
	slots []func(T)
}

func (s *QSignal[T]) Connect(slot func(T)) {
	if slot != nil {
		s.slots = append(s.slots, slot)
	}
}

func (s *QSignal[T]) Emit(val T) {
	for _, slot := range s.slots {
		slot(val)
	}
}

type QApplication struct {
	windows         []*QWindow
	popups          []*QPopupWindow
	running         bool
	exitCode        int
	darkMode        bool
	focusedInput    interface{ clearFocusOnly() }
	shutdownCleanup func()
	sdlUnload       func()
	ttfUnload       func()
}

var (
	appInstance *QApplication
	appOnce     sync.Once
)

func QApp() *QApplication {
	return appInstance
}

func NewQApplication() (*QApplication, error) {
	var initErr error
	appOnce.Do(func() {
		sdlLib := binsdl.Load()
		ttfLib := binttf.Load()

		sdl.SetHint("SDL_IME_IMPLEMENTED_UI", "composition")

		if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
			ttfLib.Unload()
			sdlLib.Unload()
			initErr = fmt.Errorf("sdl init: %w", err)
			return
		}
		if err := ttf.Init(); err != nil {
			sdl.Quit()
			ttfLib.Unload()
			sdlLib.Unload()
			initErr = fmt.Errorf("ttf init: %w", err)
			return
		}

		app := &QApplication{
			sdlUnload: sdlLib.Unload,
			ttfUnload: ttfLib.Unload,
		}
		if cleanup, err := installPlatformShutdownHook(app); err == nil && cleanup != nil {
			app.shutdownCleanup = cleanup
		}
		appInstance = app

	})
	if initErr != nil {
		return nil, initErr
	}
	return appInstance, nil
}

func (a *QApplication) SetDarkMode(dark bool) { a.darkMode = dark }

func (a *QApplication) IsDarkMode() bool { return a.darkMode }

func (a *QApplication) SetFontSize(pt float32) {
	if fm := defaultFontManager(); fm != nil {
		fm.setBaseSize(pt)
	}
}

func (a *QApplication) FontSize() float32 {
	if fm := defaultFontManager(); fm != nil {
		return fm.baseSize
	}
	return 16
}

func (a *QApplication) SetFontFile(path string) error {
	if fm := defaultFontManager(); fm != nil {
		return fm.setFontPath(path)
	}
	return nil
}

func (a *QApplication) setFocusedInput(w interface{ clearFocusOnly() }) {
	if a.focusedInput != nil && a.focusedInput != w {
		a.focusedInput.clearFocusOnly()
	}
	a.focusedInput = w
}

func (a *QApplication) registerWindow(w *QWindow) {
	a.windows = append(a.windows, w)
}

func (a *QApplication) unregisterWindow(id sdl.WindowID) {
	for i, w := range a.windows {
		if w.sdlWindowID() == id {
			a.windows = append(a.windows[:i], a.windows[i+1:]...)
			break
		}
	}
}

func (a *QApplication) WindowByID(id sdl.WindowID) *QWindow {
	for _, w := range a.windows {
		if w.sdlWindowID() == id {
			return w
		}
	}
	return nil
}

func (a *QApplication) ActiveWindow() *QWindow {
	for _, w := range a.windows {
		if w.visible && w.sdlWindow != nil {
			return w
		}
	}
	return nil
}

func (a *QApplication) pushPopup(p *QPopupWindow) {
	a.popups = append(a.popups, p)
}

func (a *QApplication) popupByID(id sdl.WindowID) *QPopupWindow {
	for _, p := range a.popups {
		if p.sdlWindowID() == id {
			return p
		}
	}
	return nil
}

func (a *QApplication) closePopupAndChildren(target *QPopupWindow) {
	idx := -1
	for i, p := range a.popups {
		if p == target {
			idx = i
			break
		}
	}
	if idx < 0 {
		target.destroy()
		return
	}
	toClose := append([]*QPopupWindow(nil), a.popups[idx:]...)
	a.popups = a.popups[:idx]
	for i := len(toClose) - 1; i >= 0; i-- {
		toClose[i].destroy()
	}
}

func (a *QApplication) CloseAllPopups() {
	if len(a.popups) == 0 {
		return
	}
	toClose := append([]*QPopupWindow(nil), a.popups...)
	a.popups = nil
	for i := len(toClose) - 1; i >= 0; i-- {
		toClose[i].destroy()
	}
}

func (a *QApplication) HasOpenPopups() bool {
	return len(a.popups) > 0
}

func (a *QApplication) Exec() int {
	a.running = true
	var event sdl.Event

	for a.running && len(a.windows) > 0 {
		for sdl.PollEvent(&event) {
			a.dispatchEvent(&event)
		}
		a.renderAll()
		sdl.Delay(16)
	}

	a.CloseAllPopups()
	if a.shutdownCleanup != nil {
		a.shutdownCleanup()
		a.shutdownCleanup = nil
	}
	for _, w := range a.windows {
		w.destroy()
	}

	a.windows = nil
	if fm := defaultFontManager(); fm != nil {
		fm.closeAll()
	}
	ttf.Quit()
	sdl.Quit()
	if a.ttfUnload != nil {
		a.ttfUnload()
	}
	if a.sdlUnload != nil {
		a.sdlUnload()
	}
	return 0
}

func (a *QApplication) Exit(returnCode int) {
	if a == nil {
		return
	}
	a.exitCode = returnCode
	a.running = false
	a.CloseAllPopups()
	for len(a.windows) > 0 {
		w := a.windows[len(a.windows)-1]
		w.Close()
	}
}

func (a *QApplication) Quit() {
	a.Exit(0)
}

func (a *QApplication) dispatchEvent(event *sdl.Event) {
	if event.Type == sdl.EVENT_QUIT {
		a.running = false
		return
	}

	winID := extractEventWindowID(event)

	// 1. 独立ポップアップウィンドウ宛てのイベント
	if pop := a.popupByID(winID); pop != nil {
		if event.Type == sdl.EVENT_WINDOW_CLOSE_REQUESTED {
			pop.Close()
			return
		}
		pop.handleWindowEvent(event)
		return
	}

	// 2. ポップアップ展開中にメインウィンドウ側がクリックされた場合は、ポップアップを閉じる
	if len(a.popups) > 0 {
		if event.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
			a.CloseAllPopups()
			// メニューバー上の別項目クリックなどはそのままメインウィンドウにも渡す
		} else if event.Type == sdl.EVENT_KEY_DOWN && event.KeyboardEvent().Key == sdl.K_ESCAPE {
			a.CloseAllPopups()
			return
		}
	}

	// 3. 通常メインウィンドウ宛てのイベント
	if win := a.WindowByID(winID); win != nil {
		if event.Type == sdl.EVENT_WINDOW_CLOSE_REQUESTED {
			win.Close()
			return
		}
		if event.Type == sdl.EVENT_WINDOW_RESIZED {
			win.onResized()
		}
		win.handleWindowEvent(event)
		if event.Type == sdl.EVENT_WINDOW_RESIZED || event.Type == sdl.EVENT_WINDOW_EXPOSED {
			a.renderAll()
		}
	}
}

func (a *QApplication) renderAll() {
	for _, w := range a.windows {
		if w.visible {
			w.renderFrame()
		}
	}
	for _, p := range a.popups {
		p.renderFrame()
	}
}

func extractEventWindowID(event *sdl.Event) sdl.WindowID {
	switch event.Type {
	case sdl.EVENT_WINDOW_RESIZED, sdl.EVENT_WINDOW_EXPOSED,
		sdl.EVENT_WINDOW_CLOSE_REQUESTED, sdl.EVENT_WINDOW_FOCUS_LOST:
		return event.WindowEvent().WindowID
	case sdl.EVENT_MOUSE_MOTION:
		return event.MouseMotionEvent().WindowID
	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		return event.MouseButtonEvent().WindowID
	case sdl.EVENT_MOUSE_WHEEL:
		return event.MouseWheelEvent().WindowID
	case sdl.EVENT_KEY_DOWN, sdl.EVENT_KEY_UP:
		return event.KeyboardEvent().WindowID
	case sdl.EVENT_TEXT_INPUT:
		return event.TextInputEvent().WindowID
	case sdl.EVENT_TEXT_EDITING:
		return event.TextEditingEvent().WindowID
	}
	return 0
}
