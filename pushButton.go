package qsdl

import (
	"math"

	"github.com/Zyko0/go-sdl3/sdl"
)

type QPushButton struct {
	QBaseWidget
	Text      string
	Enabled   bool
	Checkable bool
	Checked   bool

	checkedText        string
	hasCheckedText     bool
	checkedBgColor     sdl.Color
	hasCheckedBgColor  bool
	checkedTextColor   sdl.Color
	hasCheckedTxtColor bool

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

// SetCheckedText はチェック状態（ON）のときに表示する専用テキストを設定します。
func (b *QPushButton) SetCheckedText(text string) {
	b.checkedText = text
	b.hasCheckedText = true
}

// ClearCheckedText はチェック時専用テキストを解除し、通常の Text を表示するように戻します。
func (b *QPushButton) ClearCheckedText() {
	b.checkedText = ""
	b.hasCheckedText = false
}

// SetCheckedColors はチェック状態（ON）のときの背景色と文字色を指定します。
func (b *QPushButton) SetCheckedColors(bg, text sdl.Color) {
	b.checkedBgColor = bg
	b.hasCheckedBgColor = true
	b.checkedTextColor = text
	b.hasCheckedTxtColor = true
}

// ClearCheckedColors はチェック時専用カラー設定を解除します。
func (b *QPushButton) ClearCheckedColors() {
	b.hasCheckedBgColor = false
	b.hasCheckedTxtColor = false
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
	isChecked := b.Checkable && b.Checked
	isSunken := b.pressed || isChecked

	if !b.Enabled {
		bgR, bgG, bgB = palette.disabledSurface.R, palette.disabledSurface.G, palette.disabledSurface.B
		borderR, borderG, borderB = palette.buttonBorder.R, palette.buttonBorder.G, palette.buttonBorder.B
		textColor = palette.disabledText
	} else if b.pressed {
		bgR, bgG, bgB = palette.buttonPressed.R, palette.buttonPressed.G, palette.buttonPressed.B
		borderR, borderG, borderB = palette.accent.R, palette.accent.G, palette.accent.B
	} else if isChecked {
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
	if b.Enabled && isChecked {
		if b.hasCheckedBgColor {
			bgR, bgG, bgB, bgA = b.checkedBgColor.R, b.checkedBgColor.G, b.checkedBgColor.B, b.checkedBgColor.A
		}
		if b.hasCheckedTxtColor {
			textColor = b.checkedTextColor
		}
	}

	// 1. ボタン背景
	renderer.SetDrawColor(bgR, bgG, bgB, bgA)
	renderer.RenderFillRect(rect)

	// 2. 立体感（OFF時は上端にハイライト、ON/押下時は上端・左端に凹み影）
	if b.Enabled && bounds.H > 3 && bounds.W > 3 {
		if isSunken {
			renderer.SetDrawColor(0, 0, 0, 45)
			renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+bounds.W-2, bounds.Y+1)
			renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+1, bounds.Y+bounds.H-2)
		} else {
			highlight := palette.buttonHighlight
			renderer.SetDrawColor(highlight.R, highlight.G, highlight.B, highlight.A)
			renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+bounds.W-2, bounds.Y+1)
		}
	}

	// 3. 外枠線
	renderer.SetDrawColor(borderR, borderG, borderB, 255)
	renderer.RenderRect(rect)
	if b.Enabled && isChecked && bounds.W > 4 && bounds.H > 4 {
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	}

	// 4. 丸角（ピル型）トグルスイッチの描画
	stateIndicatorWidth := float32(0)
	if b.Checkable && bounds.W >= 64 && bounds.H >= 20 {
		const switchW float32 = 36
		const switchH float32 = 18
		const rightMargin float32 = 10

		if switchW+rightMargin+24 <= bounds.W {
			sx := bounds.X + bounds.W - rightMargin - switchW
			sy := bounds.Y + (bounds.H-switchH)/2

			trackColor := palette.border
			if !b.Enabled {
				trackColor = palette.disabledSurface
			} else if isChecked {
				trackColor = palette.accent
				if b.hasCheckedBgColor {
					trackColor = b.checkedBgColor
				}
			}

			// 外枠（1px大きめのピル）＋内側トラック（ピル）で滑らかな輪郭を描画
			borderCol := sdl.Color{R: borderR, G: borderG, B: borderB, A: 255}
			fillPill(renderer, sx, sy, switchW, switchH, borderCol)
			fillPill(renderer, sx+1, sy+1, switchW-2, switchH-2, trackColor)

			// 円形のつまみ（ノブ）
			const knobPad float32 = 2.5
			knobDiameter := switchH - knobPad*2
			knobRadius := knobDiameter / 2
			knobCY := sy + switchH/2
			knobCX := sx + knobPad + knobRadius
			if isChecked {
				knobCX = sx + switchW - knobPad - knobRadius
			}

			knobColor := sdl.Color{R: 255, G: 255, B: 255, A: 255}
			if !b.Enabled {
				knobColor = palette.disabledText
			}
			fillCircle(renderer, knobCX, knobCY, knobRadius, knobColor)

			stateIndicatorWidth = switchW + rightMargin
		}
	}

	// 5. ラベルテキスト描画（ON/OFF切り替え対応）
	labelText := b.Text
	if isChecked && b.hasCheckedText {
		labelText = b.checkedText
	}

	font := b.ResolveFont()
	if labelText != "" {
		if font == nil {
			return
		}

		const padX float32 = 10.0
		innerW := bounds.W - padX*2 - stateIndicatorWidth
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

		displayText := ElideTextTTF(font, labelText, innerW)
		textW, textH := MeasureText(font, displayText)

		textX := bounds.X + padX + (innerW-textW)/2
		textY := bounds.Y + (bounds.H-textH)/2

		if isSunken {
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

// fillPill はカプセル型（左右半円の角丸矩形）を描画します
func fillPill(renderer *sdl.Renderer, x, y, w, h float32, color sdl.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	r := h / 2
	if w < h {
		r = w / 2
	}
	renderer.SetDrawColor(color.R, color.G, color.B, color.A)

	// 中央の矩形部分
	if w > r*2 {
		renderer.RenderFillRect(&sdl.FRect{X: x + r, Y: y, W: w - r*2, H: h})
	}
	// 左右の半円部分
	fillCircle(renderer, x+r, y+r, r, color)
	fillCircle(renderer, x+w-r, y+r, r, color)
}

// fillCircle はスキャンラインで塗りつぶし円を描画します
func fillCircle(renderer *sdl.Renderer, cx, cy, r float32, color sdl.Color) {
	if r <= 0 {
		return
	}
	renderer.SetDrawColor(color.R, color.G, color.B, color.A)
	ir := int(math.Ceil(float64(r)))
	for dy := -ir; dy <= ir; dy++ {
		fdy := float32(dy)
		if fdy*fdy > r*r {
			continue
		}
		dx := float32(math.Sqrt(float64(r*r - fdy*fdy)))
		renderer.RenderLine(cx-dx, cy+fdy, cx+dx, cy+fdy)
	}
}
