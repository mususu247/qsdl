package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QToolButtonPopupMode は Qt の QToolButton::ToolButtonPopupMode に相当します。
type QToolButtonPopupMode int

const (
	QToolButtonDelayedPopup    QToolButtonPopupMode = iota // 長押しでメニュー展開
	QToolButtonMenuButtonPopup                             // 右端の矢印領域クリックでメニュー展開
	QToolButtonInstantPopup                                // ボタンクリックで即座にメニュー展開
)

const toolButtonArrowAreaW float32 = 16

// QToolButton はコンパクトなフラットボタンおよびドロップダウンメニュー付きボタンです。
type QToolButton struct {
	QBaseWidget
	Text      string
	Enabled   bool
	Checkable bool
	Checked   bool
	AutoRaise bool
	PopupMode QToolButtonPopupMode

	menu          *QMenu
	defaultAction *QAction

	hovered        bool
	arrowHovered   bool
	pressed        bool
	arrowPressed   bool
	pressStartTick uint64
	popupOpen      bool

	Clicked  QSignal[struct{}]
	Pressed  QSignal[struct{}]
	Released QSignal[struct{}]
	Toggled  QSignal[bool]
}

func NewQToolButton() *QToolButton {
	return &QToolButton{
		Text:      "...",
		Enabled:   true,
		AutoRaise: true,
		PopupMode: QToolButtonDelayedPopup,
	}
}

func (b *QToolButton) SetText(text string)      { b.Text = text }
func (b *QToolButton) SetAutoRaise(enable bool) { b.AutoRaise = enable }

func (b *QToolButton) SetMenu(menu *QMenu) {
	b.menu = menu
	if menu != nil && b.PopupMode == QToolButtonDelayedPopup {
		b.PopupMode = QToolButtonInstantPopup
	}
}

func (b *QToolButton) Menu() *QMenu                        { return b.menu }
func (b *QToolButton) SetPopupMode(m QToolButtonPopupMode) { b.PopupMode = m }

func (b *QToolButton) SetDefaultAction(act *QAction) {
	b.defaultAction = act
	if act != nil {
		b.Text = act.Text
		b.Enabled = act.Enabled
		b.Checkable = act.Checkable
		b.Checked = act.Checked
	}
}

func (b *QToolButton) SetEnabled(enabled bool) {
	b.Enabled = enabled
	if !enabled {
		b.hovered = false
		b.arrowHovered = false
		b.pressed = false
		b.arrowPressed = false
		if b.menu != nil && b.popupOpen {
			b.menu.closeAll()
		}
		b.popupOpen = false
	}
}

func (b *QToolButton) SetCheckable(checkable bool) {
	b.Checkable = checkable
	if !checkable && b.Checked {
		b.Checked = false
		b.Toggled.Emit(false)
	}
}

func (b *QToolButton) SetChecked(checked bool) {
	if !b.Checkable || b.Checked == checked {
		return
	}
	b.Checked = checked
	if b.defaultAction != nil && b.defaultAction.Checkable {
		b.defaultAction.SetChecked(checked)
	}
	b.Toggled.Emit(checked)
}

func (b *QToolButton) syncFromAction() {
	if b.defaultAction != nil {
		b.Text = b.defaultAction.Text
		b.Enabled = b.defaultAction.Enabled
		b.Checkable = b.defaultAction.Checkable
		b.Checked = b.defaultAction.Checked
	}
}

func (b *QToolButton) hasDropArrow() bool {
	return b.menu != nil
}

func (b *QToolButton) splitRects(bounds QRect) (mainRect, arrowRect QRect) {
	if !b.hasDropArrow() || b.PopupMode != QToolButtonMenuButtonPopup || bounds.W <= toolButtonArrowAreaW+12 {
		return bounds, QRect{}
	}
	mainRect = QRect{X: bounds.X, Y: bounds.Y, W: bounds.W - toolButtonArrowAreaW, H: bounds.H}
	arrowRect = QRect{X: bounds.X + bounds.W - toolButtonArrowAreaW, Y: bounds.Y, W: toolButtonArrowAreaW, H: bounds.H}
	return mainRect, arrowRect
}

func (b *QToolButton) openMenu(windowBounds QRect) {
	if b.menu == nil {
		return
	}
	bounds := b.GetBounds()
	b.menu.PopupAt(bounds.X, bounds.Y+bounds.H+1, windowBounds)
	b.popupOpen = true
}

func (b *QToolButton) triggerMain() {
	if b.defaultAction != nil {
		b.defaultAction.Trigger()
		b.syncFromAction()
	} else if b.Checkable {
		b.SetChecked(!b.Checked)
	}
	b.Clicked.Emit(struct{}{})
}

func (b *QToolButton) HandleEvent(event *sdl.Event) bool {
	b.syncFromAction()
	if !b.Enabled {
		return false
	}

	bounds := b.GetBounds()
	_, arrowRect := b.splitRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		b.hovered = bounds.Contains(me.X, me.Y)
		b.arrowHovered = arrowRect.W > 0 && arrowRect.Contains(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) || !bounds.Contains(be.X, be.Y) {
			return false
		}

		// InstantPopup モードは押下と同時にメニュー展開
		if b.menu != nil && b.PopupMode == QToolButtonInstantPopup {
			b.pressed = true
			b.openMenu(QRect{})
			return true
		}

		// MenuButtonPopup モードで右端矢印を押した場合
		if arrowRect.W > 0 && arrowRect.Contains(be.X, be.Y) {
			b.arrowPressed = true
			b.openMenu(QRect{})
			return true
		}

		b.pressed = true
		b.pressStartTick = sdl.Ticks()
		b.Pressed.Emit(struct{}{})
		return true

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if b.arrowPressed {
			b.arrowPressed = false
			return true
		}
		if b.pressed {
			b.pressed = false
			b.Released.Emit(struct{}{})
			if !b.popupOpen && bounds.Contains(be.X, be.Y) {
				b.triggerMain()
			}
			return true
		}
	}
	return false
}

func (b *QToolButton) Draw(renderer *sdl.Renderer) {
	b.syncFromAction()
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	// DelayedPopup モード時の長押しメニュー展開判定（400ms）
	if b.Enabled && b.pressed && !b.popupOpen && b.menu != nil && b.PopupMode == QToolButtonDelayedPopup {
		if sdl.Ticks()-b.pressStartTick >= 400 {
			b.openMenu(QRect{})
		}
	}

	palette := currentPalette()
	rect := sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}
	isChecked := b.Checkable && b.Checked
	isActive := b.pressed || b.arrowPressed || b.popupOpen || isChecked

	// 1. 背景と枠線（AutoRaise=true 時は通常フラット、ホバー／押下／ON時のみ描画）
	showChrome := !b.AutoRaise || b.hovered || isActive
	if showChrome {
		bg := palette.button
		border := palette.buttonBorder
		if !b.Enabled {
			bg = palette.disabledSurface
			border = palette.border
		} else if b.pressed || b.popupOpen {
			bg = palette.buttonPressed
			border = palette.accent
		} else if isChecked {
			bg = palette.buttonChecked
			border = palette.accent
		} else if b.hovered {
			bg = palette.buttonHover
			border = palette.accent
		}
		if b.hasBackgroundColor {
			bg = b.backgroundColor
		}

		drawSoftRoundedRect(renderer, rect, bg, border)

		// 非押下時の上端光沢ハイライト
		if b.Enabled && !isActive && bounds.W > 4 && bounds.H > 3 {
			hl := palette.buttonHighlight
			renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
			renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
		}
	}

	// 2. MenuButtonPopup モード時の右端ドロップダウン領域と区切り線
	mainRect, arrowRect := b.splitRects(bounds)
	textCol := palette.text
	if !b.Enabled {
		textCol = palette.disabledText
	} else if isChecked {
		textCol = palette.accent
	}
	if b.hasTextColor {
		textCol = b.textColor
	}

	if arrowRect.W > 0 {
		if showChrome {
			prevMode, _ := renderer.DrawBlendMode()
			renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
			renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 130)
			renderer.RenderLine(arrowRect.X, bounds.Y+4, arrowRect.X, bounds.Y+bounds.H-4)
			renderer.SetDrawBlendMode(prevMode)
		}

		if b.Enabled && (b.arrowHovered || b.arrowPressed || b.popupOpen) {
			arFill := palette.buttonHover
			if b.arrowPressed || b.popupOpen {
				arFill = palette.buttonPressed
			}
			drawSoftRoundedRect(
				renderer,
				sdl.FRect{X: arrowRect.X + 1, Y: arrowRect.Y + 1, W: arrowRect.W - 2, H: arrowRect.H - 2},
				arFill,
				palette.accent,
			)
		}

		// 小さい下向き矢印（▾）
		cx := arrowRect.X + arrowRect.W/2
		cy := arrowRect.Y + arrowRect.H/2
		renderer.SetDrawColor(textCol.R, textCol.G, textCol.B, textCol.A)
		for dy := float32(-1.5); dy <= 1.5; dy += 1 {
			hw := 2.0 - dy
			renderer.RenderLine(cx-hw, cy+dy, cx+hw, cy+dy)
		}
	}

	// 3. テキスト（および InstantPopup/DelayedPopup 時の右端小三角インジケーター）
	font := b.ResolveFont()
	if b.Text == "..." {
		rightExtra := float32(0)
		if b.hasDropArrow() && arrowRect.W == 0 {
			rightExtra = 8
		}
		cx := mainRect.X + (mainRect.W-rightExtra)/2
		cy := mainRect.Y + mainRect.H/2
		if b.pressed {
			cx += 1
			cy += 1
		}
		const dotRadius float32 = 1.4
		const dotGap float32 = 4.5
		fillCircle(renderer, cx-dotGap, cy, dotRadius, textCol)
		fillCircle(renderer, cx, cy, dotRadius, textCol)
		fillCircle(renderer, cx+dotGap, cy, dotRadius, textCol)
	} else if font != nil && b.Text != "" {
		padX := float32(8)
		rightExtra := float32(0)
		if b.hasDropArrow() && arrowRect.W == 0 {
			rightExtra = 10
		}
		availW := max(mainRect.W-padX*2-rightExtra, 0)
		if availW > 0 {
			prevClip, _ := renderer.ClipRect()
			renderer.SetClipRect(&sdl.Rect{
				X: int32(mainRect.X + padX - 1),
				Y: int32(mainRect.Y),
				W: int32(availW + 2),
				H: int32(mainRect.H),
			})

			disp := ElideTextTTF(font, b.Text, availW)
			tw, th := MeasureText(font, disp)
			tx := mainRect.X + padX + (availW-tw)/2
			ty := mainRect.Y + (mainRect.H-th)/2
			if b.pressed {
				tx += 1
				ty += 1
			}
			RenderText(renderer, font, disp, tx, ty, textCol)
			restoreClip(renderer, prevClip)
		}
	}

	// InstantPopup / DelayedPopup 時の右下小三角インジケーター
	if b.hasDropArrow() && arrowRect.W == 0 && bounds.W >= 24 {
		cx := bounds.X + bounds.W - 8
		cy := bounds.Y + bounds.H/2 + 1
		renderer.SetDrawColor(textCol.R, textCol.G, textCol.B, textCol.A)
		renderer.RenderLine(cx-2.5, cy-1.5, cx, cy+1.5)
		renderer.RenderLine(cx, cy+1.5, cx+2.5, cy-1.5)
	}
}

// --- ポップアップメニュー最前面制御（QWindow と自動連動） ---

func (b *QToolButton) handlePopupEvent(event *sdl.Event, windowBounds QRect) bool {
	if b.menu == nil || !b.popupOpen {
		return false
	}
	// 初回表示時にウィンドウ境界に合わせて再配置
	if b.menu.windowBounds != windowBounds {
		bounds := b.GetBounds()
		b.menu.PopupAt(bounds.X, bounds.Y+bounds.H+1, windowBounds)
	}

	switch event.Type {
	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if !b.menu.containsRecursive(be.X, be.Y) {
			b.menu.closeAll()
			b.popupOpen = false
			return !b.GetBounds().Contains(be.X, be.Y)
		}
		handled := b.menu.HandleEvent(event)
		if !b.menu.visible {
			b.popupOpen = false
		}
		return handled

	case sdl.EVENT_MOUSE_BUTTON_UP:
		handled := b.menu.HandleEvent(event)
		if !b.menu.visible {
			b.popupOpen = false
		}
		return handled

	case sdl.EVENT_KEY_DOWN:
		if event.KeyboardEvent().Key == sdl.K_ESCAPE {
			b.menu.closeAll()
			b.popupOpen = false
			return true
		}
		handled := b.menu.HandleEvent(event)
		if !b.menu.visible {
			b.popupOpen = false
		}
		return handled

	default:
		return b.menu.HandleEvent(event)
	}
}

func (b *QToolButton) drawPopup(renderer *sdl.Renderer, windowBounds QRect) {
	if b.menu != nil && b.popupOpen && b.menu.visible {
		if b.menu.windowBounds != windowBounds {
			bounds := b.GetBounds()
			b.menu.PopupAt(bounds.X, bounds.Y+bounds.H+1, windowBounds)
		}
		b.menu.Draw(renderer)
	}
}
