package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

type QPushButton struct {
	QBaseWidget
	Text      string
	Enabled   bool
	Checkable bool
	Checked   bool

	hovered bool
	pressed bool

	Clicked  QSignal[struct{}]
	Pressed  QSignal[struct{}]
	Released QSignal[struct{}]
	Toggled  QSignal[bool]
}

func NewQPushButton(text string) *QPushButton {
	return &QPushButton{
		Text:    text,
		Enabled: true,
	}
}

func (b *QPushButton) SetText(text string) {
	b.Text = text
}

func (b *QPushButton) SetEnabled(enabled bool) {
	b.Enabled = enabled
	if !enabled {
		b.hovered = false
		b.pressed = false
	}
}

// SetCheckable はボタンをトグル可能にするか切り替えます。
func (b *QPushButton) SetCheckable(checkable bool) {
	b.Checkable = checkable
	if !checkable && b.Checked {
		b.Checked = false
		b.Toggled.Emit(false)
	}
}

// SetChecked はトグル可能なボタンのチェック状態を設定します。
func (b *QPushButton) SetChecked(checked bool) {
	if !b.Checkable || b.Checked == checked {
		return
	}
	b.Checked = checked
	b.Toggled.Emit(checked)
}

func (b *QPushButton) click() {
	if b.Checkable {
		b.SetChecked(!b.Checked)
	}
	b.Clicked.Emit(struct{}{})
}

func (b *QPushButton) HandleEvent(event *sdl.Event) bool {
	if !b.Enabled {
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
		if be.Button == uint8(sdl.BUTTON_LEFT) && bounds.Contains(be.X, be.Y) {
			b.pressed = true
			b.Pressed.Emit(struct{}{})
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && b.pressed {
			wasPressed := b.pressed
			b.pressed = false
			b.Released.Emit(struct{}{})

			if wasPressed && bounds.Contains(be.X, be.Y) {
				b.click()
			}
			return true
		}
	}

	return false
}

func (b *QPushButton) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	var bgR, bgG, bgB uint8
	bgA := uint8(255)
	var borderR, borderG, borderB uint8
	palette := currentPalette()
	textColor := palette.text

	if !b.Enabled {
		bgR, bgG, bgB = palette.disabledSurface.R, palette.disabledSurface.G, palette.disabledSurface.B
		borderR, borderG, borderB = palette.buttonBorder.R, palette.buttonBorder.G, palette.buttonBorder.B
		textColor = palette.disabledText
	} else if b.pressed {
		bgR, bgG, bgB = palette.buttonPressed.R, palette.buttonPressed.G, palette.buttonPressed.B
		borderR, borderG, borderB = palette.accent.R, palette.accent.G, palette.accent.B
	} else if b.Checked {
		bgR, bgG, bgB = palette.buttonChecked.R, palette.buttonChecked.G, palette.buttonChecked.B
		borderR, borderG, borderB = palette.accent.R, palette.accent.G, palette.accent.B
	} else if b.hovered {
		bgR, bgG, bgB = palette.buttonHover.R, palette.buttonHover.G, palette.buttonHover.B
		borderR, borderG, borderB = palette.accent.R, palette.accent.G, palette.accent.B
	} else {
		bgR, bgG, bgB = palette.button.R, palette.button.G, palette.button.B
		borderR, borderG, borderB = palette.buttonBorder.R, palette.buttonBorder.G, palette.buttonBorder.B
	}
	if b.hasTextColor {
		textColor = b.textColor
	}
	if b.hasBackgroundColor {
		bgR, bgG, bgB = b.backgroundColor.R, b.backgroundColor.G, b.backgroundColor.B
		bgA = b.backgroundColor.A
	}

	renderer.SetDrawColor(bgR, bgG, bgB, bgA)
	renderer.RenderFillRect(rect)

	if b.Enabled && !b.pressed && bounds.H > 2 {
		highlight := palette.buttonHighlight
		renderer.SetDrawColor(highlight.R, highlight.G, highlight.B, highlight.A)
		renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+bounds.W-2, bounds.Y+1)
	}

	renderer.SetDrawColor(borderR, borderG, borderB, 255)
	renderer.RenderRect(rect)

	if b.Checkable && b.Checked && bounds.W >= 28 && bounds.H >= 14 {
		checkX := bounds.X + bounds.W - 20
		checkY := bounds.Y + bounds.H/2
		if !b.Enabled {
			renderer.SetDrawColor(palette.disabledText.R, palette.disabledText.G, palette.disabledText.B, palette.disabledText.A)
		} else {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		}
		renderer.RenderLine(checkX, checkY, checkX+4, checkY+4)
		renderer.RenderLine(checkX+1, checkY, checkX+5, checkY+4)
		renderer.RenderLine(checkX+4, checkY+4, checkX+11, checkY-5)
		renderer.RenderLine(checkX+5, checkY+4, checkX+12, checkY-5)
	}

	if b.Text != "" {
		font := b.ResolveFont()
		if font == nil {
			return
		}

		const padX float32 = 8.0
		innerW := bounds.W - padX*2
		if b.Checkable {
			innerW -= 20
		}
		if innerW <= 0 {
			return
		}

		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(bounds.X + padX),
			Y: int32(bounds.Y),
			W: int32(innerW),
			H: int32(bounds.H),
		})

		displayText := ElideTextTTF(font, b.Text, innerW)
		textW, textH := MeasureText(font, displayText)

		textX := bounds.X + padX + (innerW-textW)/2
		textY := bounds.Y + (bounds.H-textH)/2

		if b.pressed {
			textX += 1
			textY += 1
		}

		RenderText(renderer, font, displayText, textX, textY, textColor)

		if prevClip.W > 0 && prevClip.H > 0 {
			renderer.SetClipRect(&prevClip)
		} else {
			renderer.SetClipRect(nil)
		}
	}
}
