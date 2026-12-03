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

// QWidget はすべてのUI部品の共通インターフェースです
type QWidget interface {
	Draw(renderer *sdl.Renderer)
	HandleEvent(event *sdl.Event) bool
	GetBounds() QRect
	SetBounds(r QRect)
	Children() []QWidget
	AddChild(w QWidget)
}

// QBaseWidget は QWidget の基本実装を提供します
type QBaseWidget struct {
	bounds             QRect
	children           []QWidget
	fixedWidth         float32 // > 0 の場合は固定幅として扱う
	fixedHeight        float32 // > 0 の場合は固定高さとして扱う
	fontSize           float32 // 0 の場合は QApplication のデフォルトサイズを使用
	backgroundColor    sdl.Color
	hasBackgroundColor bool
	textColor          sdl.Color
	hasTextColor       bool
	contextMenu        *QMenu
}

func (b *QBaseWidget) GetBounds() QRect { return b.bounds }

// SetBounds を更新：固定サイズが設定されている方向は指定値を維持する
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

// SetFontSize はこのウィジェット個別のフォントサイズ（pt）を指定します（0でアプリ標準に戻す）
func (b *QBaseWidget) SetFontSize(ptSize float32) {
	b.fontSize = ptSize
}

// SetBackgroundColor はウィジェットの背景色を指定します。
func (b *QBaseWidget) SetBackgroundColor(r, g, blue, a uint8) {
	b.backgroundColor = sdl.Color{R: r, G: g, B: blue, A: a}
	b.hasBackgroundColor = true
}

// ClearBackgroundColor はウィジェットの背景色をテーマの既定値に戻します。
func (b *QBaseWidget) ClearBackgroundColor() {
	b.hasBackgroundColor = false
}

// SetTextColor はウィジェットの文字色を指定します。
func (b *QBaseWidget) SetTextColor(r, g, blue, a uint8) {
	b.textColor = sdl.Color{R: r, G: g, B: blue, A: a}
	b.hasTextColor = true
}

// ClearTextColor はウィジェットの文字色をテーマの既定値に戻します。
func (b *QBaseWidget) ClearTextColor() {
	b.hasTextColor = false
}

// ResolveFont はこのウィジェットに適用すべき *ttf.Font を返します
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

// SetContextMenu は右クリック時に開くコンテキストメニューを設定します。
func (b *QBaseWidget) SetContextMenu(menu *QMenu) {
	b.contextMenu = menu
}

func (b *QBaseWidget) ContextMenu() *QMenu {
	return b.contextMenu
}

// popupWidget インターフェースを QBaseWidget で実装（QWindow のポップアップループで自動処理される）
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

// SetFixedWidth はウィジェットの横幅を固定します（0以下で解除）。
func (b *QBaseWidget) SetFixedWidth(w float32) {
	if w < 0 {
		w = 0
	}
	b.fixedWidth = w
	if w > 0 {
		b.bounds.W = w
	}
}

// SetFixedHeight はウィジェットの高さを固定します（0以下で解除）。
func (b *QBaseWidget) SetFixedHeight(h float32) {
	if h < 0 {
		h = 0
	}
	b.fixedHeight = h
	if h > 0 {
		b.bounds.H = h
	}
}

// SetFixedSize はウィジェットの幅と高さを同時に固定します。
func (b *QBaseWidget) SetFixedSize(w, h float32) {
	b.SetFixedWidth(w)
	b.SetFixedHeight(h)
}

func (b *QBaseWidget) FixedWidth() float32  { return b.fixedWidth }
func (b *QBaseWidget) FixedHeight() float32 { return b.fixedHeight }
