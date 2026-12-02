package qsdl

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/sdl"
)

// QWindow はトップレベルウィンドウを再現します
type QWindow struct {
	title         string
	x, y          int32
	width, height int32
	geometrySet   bool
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

// SetGeometry はウィンドウの位置とサイズを設定します。
func (w *QWindow) SetGeometry(x, y, width, height int32) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("window width and height must be positive")
	}

	if w.sdlWindow != nil {
		if err := w.sdlWindow.SetPosition(x, y); err != nil {
			return fmt.Errorf("set window position: %w", err)
		}
		if err := w.sdlWindow.SetSize(width, height); err != nil {
			return fmt.Errorf("set window size: %w", err)
		}
	}

	w.x, w.y = x, y
	w.width, w.height = width, height
	w.geometrySet = true
	w.updateLayout()
	return nil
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
		if w.geometrySet {
			if err := w.sdlWindow.SetPosition(w.x, w.y); err != nil {
				w.destroy()
				return fmt.Errorf("set window position: %w", err)
			}
		}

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
	windowBounds := QRect{W: float32(w.width), H: float32(w.height)}
	if w.menuBar != nil {
		w.menuBar.windowBounds = windowBounds
		if w.menuBar.HandleEvent(event) {
			return true
		}
		if event.Type == sdl.EVENT_KEY_DOWN && w.menuBar.HandleShortcut(event.KeyboardEvent()) {
			return true
		}
	}
	if handlePopupEvents(w.centralWidget, event, windowBounds) {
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
	drawWidgetPopups(w.centralWidget, w.sdlRenderer, QRect{W: float32(w.width), H: float32(w.height)})
	if w.menuBar != nil {
		w.menuBar.DrawPopup(w.sdlRenderer)
	}

	w.sdlRenderer.Present()
}

type popupWidget interface {
	handlePopupEvent(event *sdl.Event, windowBounds QRect) bool
	drawPopup(renderer *sdl.Renderer, windowBounds QRect)
}

func handlePopupEvents(widget QWidget, event *sdl.Event, windowBounds QRect) bool {
	if widget == nil {
		return false
	}
	children := widget.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if handlePopupEvents(children[i], event, windowBounds) {
			return true
		}
	}
	if popup, ok := widget.(popupWidget); ok {
		return popup.handlePopupEvent(event, windowBounds)
	}
	return false
}

func drawWidgetPopups(widget QWidget, renderer *sdl.Renderer, windowBounds QRect) {
	if widget == nil {
		return
	}
	for _, child := range widget.Children() {
		drawWidgetPopups(child, renderer, windowBounds)
	}
	if popup, ok := widget.(popupWidget); ok {
		popup.drawPopup(renderer, windowBounds)
	}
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
