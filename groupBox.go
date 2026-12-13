package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

type QGroupBox struct {
	QBaseWidget
	Title     string
	Checkable bool
	Checked   bool
	Enabled   bool

	layout       QWidget
	checkHovered bool
	checkPressed bool
	Flat         bool
	Alignment    QAlignment

	Toggled QSignal[bool]
}

func NewQGroupBox(title string) *QGroupBox {
	return &QGroupBox{
		Title:   title,
		Checked: true,
		Enabled: true,
	}
}

func (g *QGroupBox) SetFlat(flat bool)         { g.Flat = flat }
func (g *QGroupBox) SetAlignment(a QAlignment) { g.Alignment = a }
func (g *QGroupBox) IsChecked() bool           { return g.Checked }

func (g *QGroupBox) SetTitle(title string) {
	g.Title = title
	g.updateLayout()
}

func (g *QGroupBox) SetEnabled(enabled bool) {
	g.Enabled = enabled
}

func (g *QGroupBox) SetCheckable(checkable bool) {
	g.Checkable = checkable
	if !checkable {
		g.Checked = true
	}
	g.updateLayout()
}

func (g *QGroupBox) SetChecked(checked bool) {
	if !g.Checkable || g.Checked == checked {
		return
	}
	g.Checked = checked
	g.Toggled.Emit(checked)
}

func (g *QGroupBox) isContentActive() bool {
	if !g.Enabled {
		return false
	}
	if g.Checkable && !g.Checked {
		return false
	}
	return true
}

func (g *QGroupBox) SetLayout(layout QWidget) {
	g.layout = layout
	g.children = nil
	if layout != nil {
		g.AddChild(layout)
	}
	g.updateLayout()
}

func (g *QGroupBox) Layout() QWidget {
	return g.layout
}

func (g *QGroupBox) contentPreferredSize() (float32, float32) {
	if g.fixedWidth > 0 && g.fixedHeight > 0 {
		return g.fixedWidth, g.fixedHeight
	}
	contentTop := float32(10)
	if g.Title != "" || g.Checkable {
		contentTop = g.titleHeight() + 6
	}
	var cw, ch float32
	if cp, ok := g.layout.(contentSizeProvider); ok {
		cw, ch = cp.contentPreferredSize()
	}
	w := cw + 20
	h := ch + contentTop + 10
	if g.fixedWidth > 0 {
		w = g.fixedWidth
	}
	if g.fixedHeight > 0 {
		h = g.fixedHeight
	}
	return w, h
}

func (g *QGroupBox) SetBounds(bounds QRect) {
	g.QBaseWidget.SetBounds(bounds)
	g.updateLayout()
}

func (g *QGroupBox) checkBoxRect() QRect {
	if !g.Checkable {
		return QRect{}
	}
	bounds := g.GetBounds()
	th := g.titleHeight()
	const boxSize float32 = 15
	return QRect{
		X: bounds.X + 12,
		Y: bounds.Y + (th-boxSize)/2,
		W: boxSize,
		H: boxSize,
	}
}

func (g *QGroupBox) HandleEvent(event *sdl.Event) bool {
	if !g.Enabled {
		return false
	}

	if g.Checkable {
		cbRect := g.checkBoxRect()
		switch event.Type {
		case sdl.EVENT_MOUSE_MOTION:
			me := event.MouseMotionEvent()
			g.checkHovered = cbRect.Contains(me.X, me.Y)
		case sdl.EVENT_MOUSE_BUTTON_DOWN:
			be := event.MouseButtonEvent()
			if be.Button == uint8(sdl.BUTTON_LEFT) && cbRect.Contains(be.X, be.Y) {
				g.checkPressed = true
				return true
			}
		case sdl.EVENT_MOUSE_BUTTON_UP:
			be := event.MouseButtonEvent()
			if be.Button == uint8(sdl.BUTTON_LEFT) && g.checkPressed {
				g.checkPressed = false
				if cbRect.Contains(be.X, be.Y) {
					g.SetChecked(!g.Checked)
				}
				return true
			}
		}
	}

	if !g.isContentActive() {
		return false
	}

	for i := len(g.children) - 1; i >= 0; i-- {
		if g.children[i].HandleEvent(event) {
			return true
		}
	}
	return false
}

func (g *QGroupBox) Draw(renderer *sdl.Renderer) {
	bounds := g.GetBounds()
	if bounds.W <= 4 || bounds.H <= 4 {
		return
	}

	palette := currentPalette()
	titleHeight := g.titleHeight()
	font := g.ResolveFont()

	hasHeader := g.Title != "" || g.Checkable
	frameTop := bounds.Y + 2
	if hasHeader {
		frameTop = bounds.Y + titleHeight/2
	}
	frameH := bounds.Y + bounds.H - frameTop - 2
	if frameH <= 2 {
		return
	}
	frameRect := sdl.FRect{
		X: bounds.X + 2,
		Y: frameTop,
		W: bounds.W - 4,
		H: frameH,
	}

	cardBg := palette.surface
	if g.hasBackgroundColor {
		cardBg = g.backgroundColor
	} else if app := QApp(); app != nil && !app.IsDarkMode() {
		cardBg = sdl.Color{R: 248, G: 249, B: 251, A: 255}
	}
	renderer.SetDrawColor(cardBg.R, cardBg.G, cardBg.B, cardBg.A)
	renderer.RenderFillRect(&sdl.FRect{
		X: frameRect.X + 1,
		Y: frameRect.Y + 1,
		W: max(frameRect.W-2, 0),
		H: max(frameRect.H-2, 0),
	})

	const leftStart float32 = 10
	cursorX := bounds.X + leftStart
	var titleText string
	var titleW, titleH float32

	if g.Checkable {
		cursorX += 20
	}
	if g.Title != "" && font != nil {
		availTitleW := max(bounds.W-(cursorX-bounds.X)-14, 0)
		titleText = ElideTextTTF(font, g.Title, availTitleW)
		titleW, titleH = MeasureText(font, titleText)
	}

	gapStart := bounds.X + leftStart - 4
	gapEnd := gapStart
	if g.Checkable {
		gapEnd = cursorX + 2
	}
	if titleW > 0 {
		gapEnd = cursorX + titleW + 6
	}

	l, t, r, b := frameRect.X, frameRect.Y, frameRect.X+frameRect.W-1, frameRect.Y+frameRect.H-1

	hl := palette.buttonHighlight
	renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
	if gapEnd > gapStart {
		if gapStart > l+2 {
			renderer.RenderLine(l+2, t+1, gapStart, t+1)
		}
		if gapEnd < r-2 {
			renderer.RenderLine(gapEnd, t+1, r-2, t+1)
		}
	} else {
		renderer.RenderLine(l+2, t+1, r-2, t+1)
	}
	renderer.RenderLine(l+1, t+2, l+1, b-2)

	borderCol := palette.border
	if g.Checkable && g.Checked && g.Enabled {
		borderCol = palette.buttonBorder
	}
	renderer.SetDrawColor(borderCol.R, borderCol.G, borderCol.B, borderCol.A)

	if gapEnd > gapStart {
		if gapStart > l+1 {
			renderer.RenderLine(l+1, t, gapStart, t)
		}
		if gapEnd < r-1 {
			renderer.RenderLine(gapEnd, t, r-1, t)
		}
	} else {
		renderer.RenderLine(l+1, t, r-1, t)
	}

	renderer.RenderLine(l, t+1, l, b-1)
	renderer.RenderLine(r, t+1, r, b-1)
	renderer.RenderLine(l+1, b, r-1, b)

	if g.Checkable {
		cb := g.checkBoxRect()
		cbRect := sdl.FRect{X: cb.X, Y: cb.Y, W: cb.W, H: cb.H}
		cbFill := palette.surface
		cbBorder := palette.buttonBorder
		if !g.Enabled {
			cbFill = palette.disabledSurface
			cbBorder = palette.border
		} else if g.Checked {
			cbFill = palette.accent
			cbBorder = palette.accent
		} else if g.checkHovered {
			cbFill = palette.buttonHover
			cbBorder = palette.accent
		}
		drawSoftRoundedRect(renderer, cbRect, cbFill, cbBorder)

		if g.Checked {
			chkCol := sdl.Color{R: 255, G: 255, B: 255, A: 255}
			if !g.Enabled {
				chkCol = palette.disabledText
			}
			renderer.SetDrawColor(chkCol.R, chkCol.G, chkCol.B, chkCol.A)
			renderer.RenderLine(cb.X+3.5, cb.Y+7.5, cb.X+6.5, cb.Y+10.5)
			renderer.RenderLine(cb.X+6.5, cb.Y+10.5, cb.X+11.5, cb.Y+4.5)
		}
	}

	if titleText != "" && font != nil {
		titleColor := palette.text
		if !g.Enabled {
			titleColor = palette.disabledText
		} else if g.hasTextColor {
			titleColor = g.textColor
		}
		textY := bounds.Y + (titleHeight-titleH)/2
		RenderText(renderer, font, titleText, cursorX, textY, titleColor)
	}

	for _, child := range g.children {
		child.Draw(renderer)
	}

	if !g.isContentActive() {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		veil := palette.window
		veil.A = 135
		renderer.SetDrawColor(veil.R, veil.G, veil.B, veil.A)
		renderer.RenderFillRect(&sdl.FRect{
			X: frameRect.X + 1,
			Y: bounds.Y + titleHeight,
			W: max(frameRect.W-2, 0),
			H: max(bounds.Y+bounds.H-bounds.Y-titleHeight-3, 0),
		})
		renderer.SetDrawBlendMode(prevMode)
	}
}

func (g *QGroupBox) updateLayout() {
	if g.layout == nil {
		return
	}
	bounds := g.GetBounds()
	contentTop := float32(10)
	if g.Title != "" || g.Checkable {
		contentTop = g.titleHeight() + 6
	}
	g.layout.SetBounds(QRect{
		X: bounds.X + 10,
		Y: bounds.Y + contentTop,
		W: max(bounds.W-20, 0),
		H: max(bounds.H-contentTop-10, 0),
	})
}

func (g *QGroupBox) titleHeight() float32 {
	if font := g.ResolveFont(); font != nil {
		return float32(font.Height()) + 2
	}
	return 20
}
