package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

type QCheckBox struct {
	QBaseWidget
	text    string
	checked bool
	enabled bool

	hovered bool
	pressed bool
	focused bool

	tristate   bool
	checkState int

	Toggled QSignal[bool]
	Clicked QSignal[bool]
}

func NewQCheckBox(text string) *QCheckBox {
	return &QCheckBox{
		text:    text,
		enabled: true,
	}
}

func (c *QCheckBox) SetText(text string)     { c.text = text }
func (c *QCheckBox) IsChecked() bool         { return c.checked }
func (c *QCheckBox) SetTristate(enable bool) { c.tristate = enable }
func (c *QCheckBox) CheckState() int         { return c.checkState }

func (c *QCheckBox) SetCheckState(state int) {
	c.checkState = clampInt(state, 0, 2)
	c.checked = c.checkState == 2
}

func (b *QCheckBox) SetEnabled(enabled bool) {
	b.enabled = enabled
	if !enabled {
		b.hovered = false
		b.pressed = false
		b.focused = false
	}
}

func (b *QCheckBox) SetChecked(checked bool) {
	if b.checked == checked {
		return
	}
	b.checked = checked
	b.Toggled.Emit(checked)
}

func (b *QCheckBox) toggle() {
	b.SetChecked(!b.checked)
	b.Clicked.Emit(b.checked)
}

func (b *QCheckBox) HandleEvent(event *sdl.Event) bool {
	if !b.enabled {
		return false
	}

	bounds := b.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		b.hovered = bounds.Contains(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if bounds.Contains(be.X, be.Y) {
				b.focused = true
				b.pressed = true
				return true
			}
			b.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && b.pressed {
			b.pressed = false
			if bounds.Contains(be.X, be.Y) {
				b.toggle()
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if b.focused && event.KeyboardEvent().Key == sdl.K_SPACE {
			b.toggle()
			return true
		}
	}
	return false
}

func (b *QCheckBox) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	palette := currentPalette()
	if b.hasBackgroundColor {
		color := b.backgroundColor
		renderer.SetDrawColor(color.R, color.G, color.B, color.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	boxSize := min(float32(18), max(bounds.H-4, 0), max(bounds.W-4, 0))
	if boxSize <= 0 {
		return
	}
	boxX := bounds.X + 4
	boxY := bounds.Y + (bounds.H-boxSize)/2
	boxRect := sdl.FRect{X: boxX, Y: boxY, W: boxSize, H: boxSize}

	if b.enabled && (b.hovered || b.focused) {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		ringColor := palette.accent
		ringColor.A = 55
		ringRect := sdl.FRect{X: boxX - 3, Y: boxY - 3, W: boxSize + 6, H: boxSize + 6}
		drawSoftRoundedRect(renderer, ringRect, ringColor, palette.accent)
		renderer.SetDrawBlendMode(prevMode)
	}

	boxColor := palette.surface
	borderColor := palette.buttonBorder
	if !b.enabled {
		boxColor = palette.disabledSurface
		borderColor = palette.border
	} else if b.checked {
		boxColor = palette.accent
		borderColor = palette.accent
		if b.pressed {
			boxColor = palette.imeText
			borderColor = palette.imeText
		}
	} else if b.pressed {
		boxColor = palette.buttonPressed
		borderColor = palette.accent
	} else if b.hovered {
		boxColor = palette.buttonHover
		borderColor = palette.accent
	}

	drawSoftRoundedRect(renderer, boxRect, boxColor, borderColor)

	if b.enabled && !b.checked && !b.pressed && boxSize >= 10 {
		hl := palette.buttonHighlight
		renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
		renderer.RenderLine(boxX+2, boxY+1, boxX+boxSize-3, boxY+1)
	}

	if b.checked {
		checkColor := sdl.Color{R: 255, G: 255, B: 255, A: 255}
		if !b.enabled {
			checkColor = palette.disabledText
		}
		renderer.SetDrawColor(checkColor.R, checkColor.G, checkColor.B, checkColor.A)

		s := boxSize / 18.0
		x1, y1 := boxX+4.0*s, boxY+9.2*s
		x2, y2 := boxX+7.5*s, boxY+12.8*s
		x3, y3 := boxX+14.2*s, boxY+5.2*s

		for offset := float32(-0.6); offset <= 0.6; offset += 0.6 {
			renderer.RenderLine(x1, y1+offset, x2, y2+offset)
			renderer.RenderLine(x2, y2+offset, x3, y3+offset)
		}
	}

	if b.text == "" {
		return
	}
	font := b.ResolveFont()
	if font == nil {
		return
	}

	textX := boxX + boxSize + 10
	textW := bounds.X + bounds.W - textX - 4
	if textW <= 0 {
		return
	}
	displayText := ElideTextTTF(font, b.text, textW)
	_, textH := MeasureText(font, displayText)
	textY := bounds.Y + (bounds.H-textH)/2

	textColor := palette.text
	if !b.enabled {
		textColor = palette.disabledText
	} else if b.hovered {
		textColor = palette.text
	}
	if b.hasTextColor {
		textColor = b.textColor
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(textX),
		Y: int32(bounds.Y),
		W: int32(textW),
		H: int32(bounds.H),
	})
	RenderText(renderer, font, displayText, textX, textY, textColor)
	restoreClip(renderer, prevClip)
}

func (c *QCheckBox) SizeHint() (float32, float32) {
	font := c.ResolveFont()
	h := float32(28)
	tw := float32(80)
	if font != nil {
		h = max(float32(font.Height())+10, 26)
		tw, _ = MeasureText(font, c.text)
	}
	return 18 + 8 + tw + 12, h
}
