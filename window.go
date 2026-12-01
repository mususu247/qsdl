package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QWindow はトップレベルウィンドウを再現します
type QWindow struct {
	title         string
	width, height int32
	visible       bool
	sdlWindow     *sdl.Window
	sdlRenderer   *sdl.Renderer
	menuBar       *QMenuBar
	centralWidget QWidget
	statusBar     *QStatusBar
}

const (
	defaultMenuBarHeight   int32 = 28
	defaultStatusBarHeight int32 = 24
)

func NewQWindow(title string, width, height int32) *QWindow {
	return &QWindow{
		title:  title,
		width:  width,
		height: height,
	}
}

func (w *QWindow) SetCentralWidget(widget QWidget) {
	w.centralWidget = widget
	w.updateLayout()
}

// SetMenuBar はウィンドウ上端にメニューバーを配置します。
func (w *QWindow) SetMenuBar(menuBar *QMenuBar) {
	w.menuBar = menuBar
	w.updateLayout()
}

// SetStatusBar はウィンドウ下端にステータスバーを配置します。
func (w *QWindow) SetStatusBar(statusBar *QStatusBar) {
	w.statusBar = statusBar
	w.updateLayout()
}

func (w *QWindow) Show() error {
	if w.sdlWindow == nil {
		win, ren, err := sdl.CreateWindowAndRenderer(w.title, int(w.width), int(w.height), sdl.WINDOW_RESIZABLE)
		if err != nil {
			return err
		}
		w.sdlWindow = win
		w.sdlRenderer = ren

		if app := QApp(); app != nil {
			app.registerWindow(w)
		}
	}

	w.visible = true
	w.sdlWindow.Show()
	w.updateLayout()
	return nil
}

func (w *QWindow) Close() {
	w.visible = false
	if w.sdlWindow != nil {
		id, _ := w.sdlWindow.ID()
		w.destroy()
		if app := QApp(); app != nil {
			app.unregisterWindow(id)
		}
	}
}

func (w *QWindow) destroy() {
	if w.sdlRenderer != nil {
		w.sdlRenderer.Destroy()
		w.sdlRenderer = nil
	}
	if w.sdlWindow != nil {
		w.sdlWindow.Destroy()
		w.sdlWindow = nil
	}
}

func (w *QWindow) onResized() {
	if w.sdlWindow != nil {
		if width, height, err := w.sdlWindow.Size(); err == nil {
			w.width = width
			w.height = height
			w.updateLayout()
		}
	}
}

func (w *QWindow) updateLayout() {
	contentY := int32(0)
	contentHeight := max(w.height, 0)
	if w.menuBar != nil {
		menuBarHeight := min(defaultMenuBarHeight, contentHeight)
		w.menuBar.SetBounds(QRect{
			X: 0,
			Y: 0,
			W: float32(w.width),
			H: float32(menuBarHeight),
		})
		contentY = menuBarHeight
		contentHeight -= menuBarHeight
	}
	if w.statusBar != nil {
		statusBarHeight := min(defaultStatusBarHeight, contentHeight)
		contentHeight -= statusBarHeight
		w.statusBar.SetBounds(QRect{
			X: 0,
			Y: float32(contentY + contentHeight),
			W: float32(w.width),
			H: float32(statusBarHeight),
		})
	}
	if w.centralWidget != nil {
		w.centralWidget.SetBounds(QRect{X: 0, Y: float32(contentY), W: float32(w.width), H: float32(contentHeight)})
	}
}

func (w *QWindow) HandleEvent(event *sdl.Event) bool {
	if w.menuBar != nil && w.menuBar.HandleEvent(event) {
		return true
	}
	if w.centralWidget != nil && w.centralWidget.HandleEvent(event) {
		return true
	}
	if w.statusBar != nil {
		return w.statusBar.HandleEvent(event)
	}
	return false
}

func (w *QWindow) renderFrame() {
	if w.sdlRenderer == nil {
		return
	}

	windowColor := currentPalette().window
	w.sdlRenderer.SetDrawColor(windowColor.R, windowColor.G, windowColor.B, windowColor.A)
	w.sdlRenderer.Clear()

	if w.menuBar != nil {
		w.menuBar.Draw(w.sdlRenderer)
	}
	if w.centralWidget != nil {
		w.centralWidget.Draw(w.sdlRenderer)
	}
	if w.statusBar != nil {
		w.statusBar.Draw(w.sdlRenderer)
	}
	if w.menuBar != nil {
		w.menuBar.DrawPopup(w.sdlRenderer)
	}

	w.sdlRenderer.Present()
}

// StartTextInput はこのウィンドウでのテキスト入力（IME含む）を有効化します
func (w *QWindow) StartTextInput(area *sdl.Rect) {
	if w.sdlWindow != nil {
		if area != nil {
			w.sdlWindow.SetTextInputArea(area, 0)
		}
		w.sdlWindow.StartTextInput()
	}
}

// StopTextInput はこのウィンドウでのテキスト入力を停止します
func (w *QWindow) StopTextInput() {
	if w.sdlWindow != nil {
		w.sdlWindow.StopTextInput()
	}
}
