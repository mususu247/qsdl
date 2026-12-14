package qsdl

import (
	"math"
	"time"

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
	SetGeometry(x, y, w, h float32)
	Geometry() QRect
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
	sizePolicy         QWidgetSizePolicy
	hasSizePolicy      bool
	objectName         string
	visible            bool
	hidden             bool
	toolTip            string
	minWidth           float32
	minHeight          float32
	maxWidth           float32
	maxHeight          float32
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

func (b *QBaseWidget) ResolveFont() *ttf.Font {
	size := b.fontSize
	if size <= 0 {
		if app := QApp(); app != nil {
			size = app.FontSize()
		}
		if size <= 0 {
			size = 16
		}
	}
	if fm := defaultFontManager(); fm != nil {
		return fm.fontForSize(size)
	}
	return nil
}

func (b *QBaseWidget) SetObjectName(name string) { b.objectName = name }
func (b *QBaseWidget) ObjectName() string        { return b.objectName }

func (b *QBaseWidget) SetVisible(visible bool) { b.hidden = !visible }
func (b *QBaseWidget) IsVisible() bool         { return !b.hidden }

func (b *QBaseWidget) SetToolTip(tip string) { b.toolTip = tip }
func (b *QBaseWidget) ToolTip() string       { return b.toolTip }

func (b *QBaseWidget) SetMinimumSize(w, h float32) {
	b.minWidth = max(w, 0)
	b.minHeight = max(h, 0)
}

func (b *QBaseWidget) SetMinimumWidth(w float32)  { b.minWidth = max(w, 0) }
func (b *QBaseWidget) SetMinimumHeight(h float32) { b.minHeight = max(h, 0) }

func (b *QBaseWidget) SetMaximumSize(w, h float32) {
	b.maxWidth = max(w, 0)
	b.maxHeight = max(h, 0)
}

func (b *QBaseWidget) SetMaximumWidth(w float32)  { b.maxWidth = max(w, 0) }
func (b *QBaseWidget) SetMaximumHeight(h float32) { b.maxHeight = max(h, 0) }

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

func (b *QBaseWidget) SetGeometry(x, y, w, h float32) {
	b.SetBounds(QRect{X: x, Y: y, W: w, H: h})
}

func (b *QBaseWidget) Geometry() QRect {
	return b.GetBounds()
}

func restoreClip(renderer *sdl.Renderer, prev sdl.Rect) {
	if prev.W > 0 && prev.H > 0 {
		renderer.SetClipRect(&prev)
	} else {
		renderer.SetClipRect(nil)
	}
}

func clampInt(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func normalizeTimeOnly(t time.Time) time.Time {
	if t.IsZero() {
		now := time.Now()
		return time.Date(2000, 1, 1, now.Hour(), now.Minute(), now.Second(), 0, time.Local)
	}
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

func fillCircle(renderer *sdl.Renderer, cx, cy, radius float32, color sdl.Color) {
	if radius <= 0 {
		return
	}
	renderer.SetDrawColor(color.R, color.G, color.B, color.A)
	for dy := -radius; dy <= radius; dy += 1.0 {
		if dy*dy <= radius*radius {
			halfW := float32(math.Sqrt(float64(radius*radius - dy*dy)))
			renderer.RenderLine(cx-halfW, cy+dy, cx+halfW, cy+dy)
		}
	}
}
