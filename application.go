package qsdl

import (
	"fmt"
	"os"
	"runtime"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/bin/binttf"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

// QSignal は Qt の Signal & Slot を再現します
type QSignal[T any] struct {
	slots []func(T)
}

func (s *QSignal[T]) Connect(slot func(T)) {
	s.slots = append(s.slots, slot)
}

func (s *QSignal[T]) Emit(arg T) {
	for _, slot := range s.slots {
		slot(arg)
	}
}

// QApplication は Qt の QApplication に相当します
type QApplication struct {
	args     []string
	windows  map[sdl.WindowID]*QWindow
	running  bool
	exitCode int
	darkMode bool

	QuitOnLastWindowClosed bool

	LastWindowClosed QSignal[struct{}]
	AboutToQuit      QSignal[struct{}]
	DarkModeChanged  QSignal[bool]

	sdlCloser       interface{ Unload() }
	ttfCloser       interface{ Unload() }
	fontMgr         *fontManager
	eventFilter     sdl.EventFilter
	platformCleanup func()
}

var qAppInstance *QApplication

func QApp() *QApplication {
	return qAppInstance
}

func NewQApplication(args []string) *QApplication {
	runtime.LockOSThread()
	if qAppInstance != nil {
		panic("QApplication instance already exists")
	}

	// 1. SDL3 ロード・初期化
	sdlCloser := binsdl.Load()

	// 日本語IMEのコンポジション重複表示を抑制
	sdl.SetHint("SDL_IME_IMPLEMENTED_UI", "composition")
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		sdlCloser.Unload()
		panic(fmt.Sprintf("Failed to initialize SDL3: %v", err))
	}

	// 2. SDL3_ttf (binttf) ロード・初期化
	ttfCloser := binttf.Load()
	if err := ttf.Init(); err != nil {
		ttfCloser.Unload()
		sdl.Quit()
		sdlCloser.Unload()
		panic(fmt.Sprintf("Failed to initialize SDL3_ttf: %v", err))
	}

	// 3. OS標準フォントのロード（デフォルトサイズ 14pt）
	fm, err := newFontManager(14.0)
	if err != nil {
		ttf.Quit()
		ttfCloser.Unload()
		sdl.Quit()
		sdlCloser.Unload()
		panic(fmt.Sprintf("Failed to load system font: %v", err))
	}

	app := &QApplication{
		args:                   args,
		windows:                make(map[sdl.WindowID]*QWindow),
		QuitOnLastWindowClosed: true,
		sdlCloser:              sdlCloser,
		ttfCloser:              ttfCloser,
		fontMgr:                fm,
	}

	cleanup, err := installPlatformShutdownHook(app)
	if err != nil {
		fm.closeAll()
		ttf.Quit()
		ttfCloser.Unload()
		sdl.Quit()
		sdlCloser.Unload()
		panic(fmt.Sprintf("Failed to install platform shutdown hook: %v", err))
	}
	app.platformCleanup = cleanup
	qAppInstance = app

	// リサイズドラッグ中のリアルタイム再描画用フィルター
	app.eventFilter = sdl.NewEventFilter(func(event *sdl.Event) bool {
		switch event.Type {
		case sdl.EVENT_WINDOW_RESIZED,
			sdl.EVENT_WINDOW_PIXEL_SIZE_CHANGED,
			sdl.EVENT_WINDOW_EXPOSED:
			winID := event.WindowEvent().WindowID
			if w, ok := app.windows[winID]; ok && w.visible {
				w.onResized()
				w.renderFrame()
			}
		}
		return true
	})
	sdl.AddEventWatch(app.eventFilter)

	return app
}

// SetFontSize はアプリケーション全体のデフォルトフォントサイズ（pt）を変更します
func (a *QApplication) SetFontSize(ptSize float32) error {
	if a.fontMgr == nil || ptSize <= 0 {
		return nil
	}
	if _, err := a.fontMgr.get(ptSize); err != nil {
		return err
	}
	a.fontMgr.defaultSize = ptSize
	return nil
}

// SetDarkMode はアプリケーション全体のダークモードを切り替えます。
func (a *QApplication) SetDarkMode(enabled bool) {
	if a.darkMode == enabled {
		return
	}
	a.darkMode = enabled
	a.DarkModeChanged.Emit(enabled)
}

// IsDarkMode はダークモードが有効かどうかを返します。
func (a *QApplication) IsDarkMode() bool {
	return a.darkMode
}

// FontSize は現在のデフォルトフォントサイズ（pt）を返します
func (a *QApplication) FontSize() float32 {
	if a.fontMgr == nil {
		return 14.0
	}
	return a.fontMgr.defaultSize
}

// Font は現在のデフォルトサイズの *ttf.Font を返します
func (a *QApplication) Font() *ttf.Font {
	if a.fontMgr == nil {
		return nil
	}
	f, _ := a.fontMgr.get(a.fontMgr.defaultSize)
	return f
}

// FontWithSize は指定したサイズ（pt）の *ttf.Font を返します
func (a *QApplication) FontWithSize(ptSize float32) *ttf.Font {
	if a.fontMgr == nil {
		return nil
	}
	f, _ := a.fontMgr.get(ptSize)
	return f
}

// WindowByID は指定された sdl.WindowID に対応する QWindow を返します
func (a *QApplication) WindowByID(id sdl.WindowID) *QWindow {
	return a.windows[id]
}

func (a *QApplication) registerWindow(w *QWindow) {
	if w.sdlWindow != nil {
		if id, err := w.sdlWindow.ID(); err == nil {
			a.windows[id] = w
		}
	}
}

func (a *QApplication) unregisterWindow(id sdl.WindowID) {
	delete(a.windows, id)
	if len(a.windows) == 0 {
		a.LastWindowClosed.Emit(struct{}{})
		if a.QuitOnLastWindowClosed {
			a.Quit()
		}
	}
}

func (a *QApplication) Exec() int {
	a.running = true

	defer func() {
		if a.platformCleanup != nil {
			a.platformCleanup()
		}
		a.AboutToQuit.Emit(struct{}{})
		sdl.RemoveEventWatch(a.eventFilter)
		for _, w := range a.windows {
			w.destroy()
		}
		if a.fontMgr != nil {
			a.fontMgr.closeAll()
		}
		ttf.Quit()
		a.ttfCloser.Unload()
		sdl.Quit()
		a.sdlCloser.Unload()
		qAppInstance = nil
	}()

	err := sdl.RunLoop(func() error {
		if !a.running {
			return sdl.EndLoop
		}

		var event sdl.Event
		for sdl.PollEvent(&event) {
			a.processEvent(&event)
		}

		for _, w := range a.windows {
			if w.visible {
				w.renderFrame()
			}
		}

		return nil
	})

	if err != nil && err != sdl.EndLoop {
		fmt.Fprintf(os.Stderr, "QApplication loop error: %v\n", err)
		return 1
	}

	return a.exitCode
}

func (a *QApplication) Quit() {
	a.Exit(0)
}

func (a *QApplication) Exit(returnCode int) {
	a.exitCode = returnCode
	a.running = false
}

func (a *QApplication) processEvent(event *sdl.Event) {
	switch event.Type {
	case sdl.EVENT_QUIT:
		a.Quit()

	case sdl.EVENT_WINDOW_CLOSE_REQUESTED:
		if w, ok := a.windows[event.WindowEvent().WindowID]; ok {
			w.Close()
		}

	case sdl.EVENT_WINDOW_RESIZED, sdl.EVENT_WINDOW_PIXEL_SIZE_CHANGED:
		if w, ok := a.windows[event.WindowEvent().WindowID]; ok {
			w.onResized()
		}

	case sdl.EVENT_MOUSE_MOTION:
		if w, ok := a.windows[event.MouseMotionEvent().WindowID]; ok {
			w.HandleEvent(event)
		}

	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		if w, ok := a.windows[event.MouseButtonEvent().WindowID]; ok {
			w.HandleEvent(event)
		}

	case sdl.EVENT_MOUSE_WHEEL:
		if w, ok := a.windows[event.MouseWheelEvent().WindowID]; ok {
			w.HandleEvent(event)
		}

	case sdl.EVENT_KEY_DOWN, sdl.EVENT_KEY_UP:
		if w, ok := a.windows[event.KeyboardEvent().WindowID]; ok {
			w.HandleEvent(event)
		}

	case sdl.EVENT_TEXT_INPUT:
		if w, ok := a.windows[event.TextInputEvent().WindowID]; ok {
			w.HandleEvent(event)
		}

	case sdl.EVENT_TEXT_EDITING:
		if w, ok := a.windows[event.TextEditingEvent().WindowID]; ok {
			w.HandleEvent(event)
		}
	}
}

// SetFontFile はアプリケーション全体で使用するフォントファイル（.ttf / .ttc）を変更します
func (a *QApplication) SetFontFile(fontPath string) error {
	if a.fontMgr == nil {
		return fmt.Errorf("font manager is not initialized")
	}
	return a.fontMgr.setFontPath(fontPath)
}

// FontFile は現在使用中のフォントファイルパスを返します
func (a *QApplication) FontFile() string {
	if a.fontMgr == nil {
		return ""
	}
	return a.fontMgr.fontPath
}
