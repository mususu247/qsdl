package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

// QGroupBox はタイトル付きの枠内にウィジェットをまとめます。
type QGroupBox struct {
	QBaseWidget
	Title  string
	layout QWidget
}

func NewQGroupBox(title string) *QGroupBox {
	return &QGroupBox{Title: title}
}

func (g *QGroupBox) SetTitle(title string) {
	g.Title = title
	g.updateLayout()
}

func (g *QGroupBox) SetLayout(layout QWidget) {
	g.layout = layout
	g.children = nil
	if layout != nil {
		g.AddChild(layout)
	}
	g.updateLayout()
}

func (g *QGroupBox) SetBounds(bounds QRect) {
	g.QBaseWidget.SetBounds(bounds)
	g.updateLayout()
}

func (g *QGroupBox) HandleEvent(event *sdl.Event) bool {
	for i := len(g.children) - 1; i >= 0; i-- {
		if g.children[i].HandleEvent(event) {
			return true
		}
	}
	return false
}

func (g *QGroupBox) Draw(renderer *sdl.Renderer) {
	bounds := g.GetBounds()
	if bounds.W <= 2 || bounds.H <= 2 {
		return
	}

	palette := currentPalette()
	if g.hasBackgroundColor {
		color := g.backgroundColor
		renderer.SetDrawColor(color.R, color.G, color.B, color.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	titleHeight := g.titleHeight()
	font := g.ResolveFont()
	title := g.Title
	var titleW, titleH float32
	if title != "" && font != nil {
		title = ElideTextTTF(font, title, max(bounds.W-24, 0))
		titleW, titleH = MeasureText(font, title)
	}
	frameTop := bounds.Y + 1
	if g.Title != "" {
		frameTop = bounds.Y + titleHeight/2
	}
	frame := &sdl.FRect{
		X: bounds.X + 1,
		Y: frameTop,
		W: bounds.W - 2,
		H: bounds.Y + bounds.H - frameTop - 1,
	}
	if frame.H <= 0 {
		return
	}
	renderer.SetDrawColor(palette.buttonBorder.R, palette.buttonBorder.G, palette.buttonBorder.B, palette.buttonBorder.A)
	if titleW <= 0 {
		renderer.RenderRect(frame)
	} else {
		left, right, bottom := frame.X, frame.X+frame.W, frame.Y+frame.H
		gapStart := bounds.X + 8
		gapEnd := gapStart
		if titleW > 0 {
			gapEnd = bounds.X + 16 + titleW
		}
		if gapStart > left {
			renderer.RenderLine(left, frame.Y, gapStart, frame.Y)
		}
		if gapEnd < right {
			renderer.RenderLine(gapEnd, frame.Y, right, frame.Y)
		}
		renderer.RenderLine(left, frame.Y, left, bottom)
		renderer.RenderLine(right, frame.Y, right, bottom)
		renderer.RenderLine(left, bottom, right, bottom)
	}

	if title != "" && font != nil {
		titleColor := palette.text
		if g.hasTextColor {
			titleColor = g.textColor
		}
		RenderText(renderer, font, title, bounds.X+12, bounds.Y+(titleHeight-titleH)/2, titleColor)
	}

	for _, child := range g.children {
		child.Draw(renderer)
	}
}

func (g *QGroupBox) updateLayout() {
	if g.layout == nil {
		return
	}
	bounds := g.GetBounds()
	contentTop := float32(8)
	if g.Title != "" {
		contentTop = g.titleHeight() + 8
	}
	g.layout.SetBounds(QRect{
		X: bounds.X + 8,
		Y: bounds.Y + contentTop,
		W: max(bounds.W-16, 0),
		H: max(bounds.H-contentTop-8, 0),
	})
}

func (g *QGroupBox) titleHeight() float32 {
	if font := g.ResolveFont(); font != nil {
		return float32(font.Height())
	}
	return 18
}
