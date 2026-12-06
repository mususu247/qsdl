package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QCommandLinkButton はタイトルと補足説明文、右向き矢印アイコンを持つウィザード風ボタンです。
type QCommandLinkButton struct {
	QBaseWidget
	Text        string
	Description string
	Enabled     bool
	Checkable   bool
	Checked     bool
	Flat        bool

	hovered bool
	pressed bool
	focused bool

	Clicked  QSignal[struct{}]
	Pressed  QSignal[struct{}]
	Released QSignal[struct{}]
	Toggled  QSignal[bool]
}

func NewQCommandLinkButton(text, description string) *QCommandLinkButton {
	return &QCommandLinkButton{
		Text:        text,
		Description: description,
		Enabled:     true,
		Flat:        true,
	}
}

func (b *QCommandLinkButton) SetText(text string)        { b.Text = text }
func (b *QCommandLinkButton) SetDescription(desc string) { b.Description = desc }
func (b *QCommandLinkButton) SetFlat(flat bool)          { b.Flat = flat }

func (b *QCommandLinkButton) SetEnabled(enabled bool) {
	b.Enabled = enabled
	if !enabled {
		b.hovered = false
		b.pressed = false
		b.focused = false
	}
}

func (b *QCommandLinkButton) SetCheckable(checkable bool) {
	b.Checkable = checkable
	if !checkable && b.Checked {
		b.Checked = false
		b.Toggled.Emit(false)
	}
}

func (b *QCommandLinkButton) SetChecked(checked bool) {
	if !b.Checkable || b.Checked == checked {
		return
	}
	b.Checked = checked
	b.Toggled.Emit(checked)
}

func (b *QCommandLinkButton) triggerClick() {
	if b.Checkable {
		b.SetChecked(!b.Checked)
	}
	b.Clicked.Emit(struct{}{})
}

func (b *QCommandLinkButton) HandleEvent(event *sdl.Event) bool {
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
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if bounds.Contains(be.X, be.Y) {
				b.focused = true
				b.pressed = true
				b.Pressed.Emit(struct{}{})
				return true
			}
			b.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && b.pressed {
			b.pressed = false
			b.Released.Emit(struct{}{})
			if bounds.Contains(be.X, be.Y) {
				b.triggerClick()
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if b.focused {
			ke := event.KeyboardEvent()
			if ke.Key == sdl.K_RETURN || ke.Key == sdl.K_KP_ENTER || ke.Key == sdl.K_SPACE {
				b.triggerClick()
				return true
			}
		}
	}
	return false
}

func (b *QCommandLinkButton) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 4 || bounds.H <= 4 {
		return
	}
	palette := currentPalette()
	rect := sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	isChecked := b.Checkable && b.Checked
	showCard := !b.Flat || b.hovered || b.pressed || b.focused || isChecked

	// 1. カード背景と枠線（Flat=true 時はホバー・選択・押下時のみ浮き上がる）
	if showCard {
		bg := palette.surface
		border := palette.border
		if !b.Enabled {
			bg = palette.disabledSurface
		} else if b.pressed {
			bg = palette.buttonPressed
			border = palette.accent
		} else if isChecked {
			bg = palette.buttonChecked
			border = palette.accent
		} else if b.hovered {
			bg = palette.buttonHover
			border = palette.accent
		} else if b.focused {
			border = palette.accent
		}
		if b.hasBackgroundColor {
			bg = b.backgroundColor
		}

		drawSoftRoundedRect(renderer, rect, bg, border)

		// 非押下時の上端光沢ハイライト
		if b.Enabled && !b.pressed && bounds.W > 6 && bounds.H > 4 {
			hl := palette.buttonHighlight
			renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
			renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
		}
	}

	pressOff := float32(0)
	if b.pressed && b.Enabled {
		pressOff = 1
	}

	// 2. 左端の丸型アクセント矢印アイコン（→）
	const iconRadius float32 = 12
	iconCX := bounds.X + 14 + iconRadius + pressOff
	iconCY := bounds.Y + min(bounds.H/2, 24) + pressOff

	badgeBg := palette.accent
	arrowCol := selectionTextColor()
	if !b.Enabled {
		badgeBg = palette.disabledSurface
		arrowCol = palette.disabledText
	} else if b.pressed {
		badgeBg = palette.imeText
	}
	fillCircle(renderer, iconCX, iconCY, iconRadius, badgeBg)

	// 右向き矢印（→）の描画（太線）
	renderer.SetDrawColor(arrowCol.R, arrowCol.G, arrowCol.B, arrowCol.A)
	// 水平軸（2px）
	renderer.RenderLine(iconCX-5, iconCY-0.5, iconCX+5, iconCY-0.5)
	renderer.RenderLine(iconCX-5, iconCY+0.5, iconCX+5, iconCY+0.5)
	// 矢じり（2px）
	renderer.RenderLine(iconCX+1, iconCY-4.5, iconCX+5.5, iconCY)
	renderer.RenderLine(iconCX+1, iconCY-3.5, iconCX+4.5, iconCY)
	renderer.RenderLine(iconCX+1, iconCY+4.5, iconCX+5.5, iconCY)
	renderer.RenderLine(iconCX+1, iconCY+3.5, iconCX+4.5, iconCY)

	// 3. タイトル＆補足説明文の2段テキスト描画
	descFont := b.ResolveFont()
	if descFont == nil {
		return
	}
	titleFont := descFont

	// タイトルは基準より少し大きめ（+2pt）のフォントを取得して強調する
	basePt := b.fontSize
	if basePt <= 0 {
		if app := QApp(); app != nil {
			basePt = app.FontSize()
		} else {
			basePt = 16
		}
	}

	textLeft := bounds.X + 14 + iconRadius*2 + 12 + pressOff
	textAvailW := max(bounds.X+bounds.W-textLeft-12, 0)
	if textAvailW <= 0 {
		return
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(textLeft),
		Y: int32(bounds.Y + 4),
		W: int32(textAvailW),
		H: int32(max(bounds.H-8, 0)),
	})

	titleCol := palette.accent
	if !b.Enabled {
		titleCol = palette.disabledText
	} else if b.hasTextColor {
		titleCol = b.textColor
	}

	descCol := palette.placeholder
	if !b.Enabled {
		descCol = palette.disabledText
	} else if b.hovered || isChecked {
		descCol = palette.text
	}

	titleH := float32(titleFont.Height())
	descH := float32(descFont.Height())

	if b.Description == "" {
		// タイトルのみの場合は縦中央配置
		dispTitle := ElideTextTTF(titleFont, b.Text, textAvailW)
		ty := bounds.Y + (bounds.H-titleH)/2 + pressOff
		RenderText(renderer, titleFont, dispTitle, textLeft, ty, titleCol)
	} else {
		// タイトル＋説明文の2段配置
		const lineGap float32 = 3
		totalTextH := titleH + lineGap + descH
		startY := bounds.Y + max((bounds.H-totalTextH)/2, 6) + pressOff

		dispTitle := ElideTextTTF(titleFont, b.Text, textAvailW)
		RenderText(renderer, titleFont, dispTitle, textLeft, startY, titleCol)

		dispDesc := ElideTextTTF(descFont, b.Description, textAvailW)
		RenderText(renderer, descFont, dispDesc, textLeft, startY+titleH+lineGap, descCol)
	}

	restoreClip(renderer, prevClip)
}
