package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type QRect struct {
	X, Y, W, H float32
}

func (r QRect) Contains(px, py float32) bool {
	return px >= r.X && px <= r.X+r.W && py >= r.Y && py <= r.Y+r.H
}

type QWidget interface {
	Draw(renderer *sdl.Renderer)
	HandleEvent(event *sdl.Event) bool
	GetBounds() QRect
	SetBounds(r QRect)
	Children() []QWidget
	AddChild(w QWidget)
}

type QBaseWidget struct {
	bounds             QRect
	children           []QWidget
	fixedWidth         float32
	fixedHeight        float32
	fontSize           float32
	backgroundColor    sdl.Color
	hasBackgroundColor bool
	textColor          sdl.Color
	hasTextColor       bool
	contextMenu        *QMenu
}

func (b *QBaseWidget) GetBounds() QRect { return b.bounds }

func (b *QBaseWidget) SetBounds(r QRect) {
	if b.fixedWidth > 0 {
		r.W = b.fixedWidth
	}
	if b.fixedHeight > 0 {
		r.H = b.fixedHeight
	}
	b.bounds = r
}

func (b *QBaseWidget) Children() []QWidget { return b.children }
func (b *QBaseWidget) AddChild(w QWidget)  { b.children = append(b.children, w) }

func (b *QBaseWidget) SetFontSize(ptSize float32) {
	b.fontSize = ptSize
}

func (b *QBaseWidget) SetBackgroundColor(r, g, blue, a uint8) {
	b.backgroundColor = sdl.Color{R: r, G: g, B: blue, A: a}
	b.hasBackgroundColor = true
}

func (b *QBaseWidget) ClearBackgroundColor() {
	b.hasBackgroundColor = false
}

func (b *QBaseWidget) SetTextColor(r, g, blue, a uint8) {
	b.textColor = sdl.Color{R: r, G: g, B: blue, A: a}
	b.hasTextColor = true
}

func (b *QBaseWidget) ClearTextColor() {
	b.hasTextColor = false
}

func (b *QBaseWidget) ResolveFont() *ttf.Font {
	app := QApp()
	if app == nil {
		return nil
	}
	if b.fontSize > 0 {
		return app.FontWithSize(b.fontSize)
	}
	return app.Font()
}

func (b *QBaseWidget) Draw(renderer *sdl.Renderer) {
	if b.hasBackgroundColor {
		bounds := b.GetBounds()
		if bounds.W > 0 && bounds.H > 0 {
			color := b.backgroundColor
			renderer.SetDrawColor(color.R, color.G, color.B, color.A)
			renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
		}
	}
	for _, child := range b.children {
		child.Draw(renderer)
	}
}

func (b *QBaseWidget) HandleEvent(event *sdl.Event) bool {
	for i := len(b.children) - 1; i >= 0; i-- {
		if b.children[i].HandleEvent(event) {
			return true
		}
	}
	return false
}

func (b *QBaseWidget) SetContextMenu(menu *QMenu) {
	b.contextMenu = menu
}

func (b *QBaseWidget) ContextMenu() *QMenu {
	return b.contextMenu
}

func (b *QBaseWidget) handlePopupEvent(event *sdl.Event, windowBounds QRect) bool {
	if b.contextMenu != nil && b.contextMenu.visible {
		switch event.Type {
		case sdl.EVENT_MOUSE_BUTTON_DOWN:
			be := event.MouseButtonEvent()
			if !b.contextMenu.containsRecursive(be.X, be.Y) {
				b.contextMenu.closeAll()
				return be.Button == uint8(sdl.BUTTON_LEFT)
			}
			return b.contextMenu.HandleEvent(event)
		case sdl.EVENT_KEY_DOWN:
			if event.KeyboardEvent().Key == sdl.K_ESCAPE {
				b.contextMenu.closeAll()
				return true
			}
			return b.contextMenu.HandleEvent(event)
		default:
			return b.contextMenu.HandleEvent(event)
		}
	}

	if b.contextMenu != nil && event.Type == sdl.EVENT_MOUSE_BUTTON_DOWN {
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_RIGHT) && b.GetBounds().Contains(be.X, be.Y) {
			b.contextMenu.PopupAt(be.X, be.Y, windowBounds)
			return true
		}
	}
	return false
}

func (b *QBaseWidget) drawPopup(renderer *sdl.Renderer, windowBounds QRect) {
	if b.contextMenu != nil && b.contextMenu.visible {
		b.contextMenu.Draw(renderer)
	}
}

func (b *QBaseWidget) SetFixedWidth(w float32) {
	if w < 0 {
		w = 0
	}
	b.fixedWidth = w
	if w > 0 {
		b.bounds.W = w
	}
}

func (b *QBaseWidget) SetFixedHeight(h float32) {
	if h < 0 {
		h = 0
	}
	b.fixedHeight = h
	if h > 0 {
		b.bounds.H = h
	}
}

func (b *QBaseWidget) SetFixedSize(w, h float32) {
	b.SetFixedWidth(w)
	b.SetFixedHeight(h)
}

func (b *QBaseWidget) FixedWidth() float32  { return b.fixedWidth }
func (b *QBaseWidget) FixedHeight() float32 { return b.fixedHeight }
