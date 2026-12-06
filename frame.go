package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

// QFrameShape は Qt の QFrame::Shape に相当する枠線の形状です。
type QFrameShape int

const (
	QFrameNoFrame     QFrameShape = iota // 枠線なし
	QFrameBox                            // シンプルな矩形枠
	QFramePanel                          // 立体的なパネル枠
	QFrameStyledPanel                    // Qt6 Fusion 風の角丸パネル
	QFrameHLine                          // 水平区切り線（セパレーター）
	QFrameVLine                          // 垂直区切り線（セパレーター）
)

// QFrameShadow は Qt の QFrame::Shadow に相当する立体表現です。
type QFrameShadow int

const (
	QFramePlain  QFrameShadow = iota // フラットな単色線
	QFrameRaised                     // 浮き上がった立体感
	QFrameSunken                     // 凹んだ立体感
)

// QFrame は枠線や区切り線を表示するコンテナウィジェットです。
type QFrame struct {
	QBaseWidget
	shape        QFrameShape
	shadow       QFrameShadow
	lineWidth    float32
	midLineWidth float32
	padding      float32
	layout       QWidget
}

func NewQFrame() *QFrame {
	return &QFrame{
		shape:     QFrameStyledPanel,
		shadow:    QFramePlain,
		lineWidth: 1,
		padding:   6,
	}
}

func (f *QFrame) SetFrameShape(shape QFrameShape) {
	f.shape = shape
	f.updateLayout()
}

func (f *QFrame) FrameShape() QFrameShape { return f.shape }

func (f *QFrame) SetFrameShadow(shadow QFrameShadow) {
	f.shadow = shadow
}

func (f *QFrame) FrameShadow() QFrameShadow { return f.shadow }

// SetFrameStyle は Shape と Shadow を同時に設定します（Qtの setFrameStyle に相当）。
func (f *QFrame) SetFrameStyle(shape QFrameShape, shadow QFrameShadow) {
	f.shape = shape
	f.shadow = shadow
	f.updateLayout()
}

func (f *QFrame) SetLineWidth(w float32) {
	if w >= 0 {
		f.lineWidth = w
		f.updateLayout()
	}
}

func (f *QFrame) LineWidth() float32 { return f.lineWidth }

func (f *QFrame) SetMidLineWidth(w float32) {
	if w >= 0 {
		f.midLineWidth = w
		f.updateLayout()
	}
}

func (f *QFrame) SetContentsPadding(pad float32) {
	if pad >= 0 {
		f.padding = pad
		f.updateLayout()
	}
}

func (f *QFrame) SetLayout(layout QWidget) {
	f.layout = layout
	f.children = nil
	if layout != nil {
		f.AddChild(layout)
	}
	f.updateLayout()
}

func (f *QFrame) SetBounds(bounds QRect) {
	f.QBaseWidget.SetBounds(bounds)
	f.updateLayout()
}

func (f *QFrame) frameInset() float32 {
	if f.shape == QFrameNoFrame || f.shape == QFrameHLine || f.shape == QFrameVLine {
		return f.padding
	}
	return f.padding + f.lineWidth + f.midLineWidth
}

func (f *QFrame) updateLayout() {
	if f.layout == nil {
		return
	}
	bounds := f.GetBounds()
	inset := f.frameInset()
	f.layout.SetBounds(QRect{
		X: bounds.X + inset,
		Y: bounds.Y + inset,
		W: max(bounds.W-inset*2, 0),
		H: max(bounds.H-inset*2, 0),
	})
}

func (f *QFrame) contentPreferredSize() (float32, float32) {
	if f.fixedWidth > 0 && f.fixedHeight > 0 {
		return f.fixedWidth, f.fixedHeight
	}
	if f.shape == QFrameHLine {
		w := float32(40)
		if f.fixedWidth > 0 {
			w = f.fixedWidth
		}
		h := max(f.lineWidth*2+4, 8)
		if f.fixedHeight > 0 {
			h = f.fixedHeight
		}
		return w, h
	}
	if f.shape == QFrameVLine {
		w := max(f.lineWidth*2+4, 8)
		if f.fixedWidth > 0 {
			w = f.fixedWidth
		}
		h := float32(40)
		if f.fixedHeight > 0 {
			h = f.fixedHeight
		}
		return w, h
	}

	inset := f.frameInset() * 2
	var cw, ch float32
	if cp, ok := f.layout.(contentSizeProvider); ok {
		cw, ch = cp.contentPreferredSize()
	}
	w, h := cw+inset, ch+inset
	if f.fixedWidth > 0 {
		w = f.fixedWidth
	}
	if f.fixedHeight > 0 {
		h = f.fixedHeight
	}
	return w, h
}

func (f *QFrame) HandleEvent(event *sdl.Event) bool {
	for i := len(f.children) - 1; i >= 0; i-- {
		if f.children[i].HandleEvent(event) {
			return true
		}
	}
	return false
}
func (f *QFrame) Draw(renderer *sdl.Renderer) {
	bounds := f.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	// 1. 水平区切り線（HLine）と垂直区切り線（VLine）
	if f.shape == QFrameHLine {
		f.drawHLine(renderer, bounds, palette)
		for _, child := range f.children {
			child.Draw(renderer)
		}
		return
	}
	if f.shape == QFrameVLine {
		f.drawVLine(renderer, bounds, palette)
		for _, child := range f.children {
			child.Draw(renderer)
		}
		return
	}

	// 2. パネル背景の塗りつぶし
	hasDefaultCard := f.shape == QFrameStyledPanel || f.shape == QFramePanel
	if f.hasBackgroundColor || hasDefaultCard {
		bg := palette.surface
		if f.hasBackgroundColor {
			bg = f.backgroundColor
		} else if app := QApp(); app != nil && !app.IsDarkMode() {
			bg = sdl.Color{R: 250, G: 251, B: 253, A: 255}
		}

		if f.shape == QFrameStyledPanel && f.shadow == QFramePlain {
			drawSoftRoundedRect(
				renderer,
				sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H},
				bg,
				palette.border,
			)
		} else {
			renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
			renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
		}
	}

	// 3. 枠線（Box / Panel / StyledPanel）の描画
	if f.shape != QFrameNoFrame && f.lineWidth > 0 {
		if f.shape == QFrameStyledPanel && f.shadow == QFramePlain {
			// 上端の微細ハイライトを追加して Qt6 Fusion 風にする
			if bounds.W > 4 && bounds.H > 3 {
				hl := palette.buttonHighlight
				renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
				renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
			}
		} else {
			f.drawBevelRect(renderer, bounds, palette)
		}
	}

	// 4. 子ウィジェット描画
	for _, child := range f.children {
		child.Draw(renderer)
	}
}

func (f *QFrame) drawBevelRect(renderer *sdl.Renderer, bounds QRect, palette qThemePalette) {
	lightCol := palette.buttonHighlight
	darkCol := palette.buttonBorder
	if app := QApp(); app != nil && app.IsDarkMode() {
		darkCol = sdl.Color{R: 18, G: 21, B: 26, A: 255}
	}

	var topLeft, bottomRight sdl.Color
	switch f.shadow {
	case QFrameRaised:
		topLeft = lightCol
		bottomRight = darkCol
	case QFrameSunken:
		topLeft = darkCol
		bottomRight = lightCol
	default: // QFramePlain
		topLeft = palette.border
		bottomRight = palette.border
	}

	steps := int(max(f.lineWidth, 1))
	for i := 0; i < steps; i++ {
		off := float32(i)
		l := bounds.X + off
		t := bounds.Y + off
		r := bounds.X + bounds.W - 1 - off
		b := bounds.Y + bounds.H - 1 - off
		if r <= l || b <= t {
			break
		}

		renderer.SetDrawColor(topLeft.R, topLeft.G, topLeft.B, topLeft.A)
		renderer.RenderLine(l, t, r, t)
		renderer.RenderLine(l, t, l, b)

		renderer.SetDrawColor(bottomRight.R, bottomRight.G, bottomRight.B, bottomRight.A)
		renderer.RenderLine(l, b, r, b)
		renderer.RenderLine(r, t, r, b)
	}

	// Box 形状で Raised / Sunken の場合は内側にもう1段反転ベベルを引く（Qt6の Box 立体表現）
	if f.shape == QFrameBox && f.shadow != QFramePlain {
		off := float32(steps) + f.midLineWidth
		l := bounds.X + off
		t := bounds.Y + off
		r := bounds.X + bounds.W - 1 - off
		b := bounds.Y + bounds.H - 1 - off
		if r > l && b > t {
			renderer.SetDrawColor(bottomRight.R, bottomRight.G, bottomRight.B, bottomRight.A)
			renderer.RenderLine(l, t, r, t)
			renderer.RenderLine(l, t, l, b)

			renderer.SetDrawColor(topLeft.R, topLeft.G, topLeft.B, topLeft.A)
			renderer.RenderLine(l, b, r, b)
			renderer.RenderLine(r, t, r, b)
		}
	}
}

func (f *QFrame) drawHLine(renderer *sdl.Renderer, bounds QRect, palette qThemePalette) {
	cy := bounds.Y + bounds.H/2
	x1 := bounds.X + 2
	x2 := bounds.X + bounds.W - 2
	if x2 <= x1 {
		return
	}

	switch f.shadow {
	case QFrameSunken:
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(x1, cy-0.5, x2, cy-0.5)
		renderer.SetDrawColor(palette.buttonHighlight.R, palette.buttonHighlight.G, palette.buttonHighlight.B, palette.buttonHighlight.A)
		renderer.RenderLine(x1, cy+0.5, x2, cy+0.5)
	case QFrameRaised:
		renderer.SetDrawColor(palette.buttonHighlight.R, palette.buttonHighlight.G, palette.buttonHighlight.B, palette.buttonHighlight.A)
		renderer.RenderLine(x1, cy-0.5, x2, cy-0.5)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(x1, cy+0.5, x2, cy+0.5)
	default:
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(x1, cy, x2, cy)
	}
}

func (f *QFrame) drawVLine(renderer *sdl.Renderer, bounds QRect, palette qThemePalette) {
	cx := bounds.X + bounds.W/2
	y1 := bounds.Y + 2
	y2 := bounds.Y + bounds.H - 2
	if y2 <= y1 {
		return
	}

	switch f.shadow {
	case QFrameSunken:
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(cx-0.5, y1, cx-0.5, y2)
		renderer.SetDrawColor(palette.buttonHighlight.R, palette.buttonHighlight.G, palette.buttonHighlight.B, palette.buttonHighlight.A)
		renderer.RenderLine(cx+0.5, y1, cx+0.5, y2)
	case QFrameRaised:
		renderer.SetDrawColor(palette.buttonHighlight.R, palette.buttonHighlight.G, palette.buttonHighlight.B, palette.buttonHighlight.A)
		renderer.RenderLine(cx-0.5, y1, cx-0.5, y2)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(cx+0.5, y1, cx+0.5, y2)
	default:
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(cx, y1, cx, y2)
	}
}
