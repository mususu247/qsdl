package qsdl

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/sdl"
)

const (
	comboBoxItemHeight   float32 = 28
	comboBoxMaxItemCount         = 6
	comboBoxArrowWidth   float32 = 28
	comboBoxPopupPadY    float32 = 4
)

// QComboBox は項目から一つを選ぶドロップダウンウィジェットです。
type QComboBox struct {
	QBaseWidget
	Enabled bool

	items        []string
	currentIndex int
	popupOpen    bool
	hovered      bool
	pressed      bool
	focused      bool
	hoveredIndex int
	pressedIndex int
	firstVisible int

	CurrentIndexChanged QSignal[int]
	CurrentTextChanged  QSignal[string]
	Activated           QSignal[int]
}

func NewQComboBox() *QComboBox {
	return &QComboBox{
		Enabled:      true,
		currentIndex: -1,
		hoveredIndex: -1,
		pressedIndex: -1,
	}
}

func (b *QComboBox) AddItem(text string) {
	b.items = append(b.items, text)
	if b.currentIndex < 0 {
		b.setCurrentIndex(0)
	}
}

func (b *QComboBox) Items() []string {
	return append([]string(nil), b.items...)
}

func (b *QComboBox) CurrentIndex() int {
	return b.currentIndex
}

func (b *QComboBox) CurrentText() string {
	if b.currentIndex < 0 || b.currentIndex >= len(b.items) {
		return ""
	}
	return b.items[b.currentIndex]
}

func (b *QComboBox) SetCurrentIndex(index int) error {
	if index < -1 || index >= len(b.items) {
		return fmt.Errorf("combo box index %d is out of range", index)
	}
	b.setCurrentIndex(index)
	return nil
}

func (b *QComboBox) Clear() {
	if len(b.items) == 0 {
		return
	}
	oldIndex := b.currentIndex
	oldText := b.CurrentText()
	b.items = nil
	b.popupOpen = false
	b.firstVisible = 0
	b.currentIndex = -1
	if oldIndex != -1 {
		b.CurrentIndexChanged.Emit(-1)
		if oldText != "" {
			b.CurrentTextChanged.Emit("")
		}
	}
}

func (b *QComboBox) SetEnabled(enabled bool) {
	b.Enabled = enabled
	if !enabled {
		b.popupOpen = false
		b.pressed = false
		b.focused = false
	}
}

func (b *QComboBox) setCurrentIndex(index int) {
	oldIndex := b.currentIndex
	oldText := b.CurrentText()
	if oldIndex == index {
		return
	}
	b.currentIndex = index
	newText := b.CurrentText()
	b.CurrentIndexChanged.Emit(index)
	if oldText != newText {
		b.CurrentTextChanged.Emit(newText)
	}
}

func (b *QComboBox) HandleEvent(event *sdl.Event) bool {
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
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			b.pressed = true
			b.focused = true
			return true
		}
		b.focused = false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && b.pressed {
			b.pressed = false
			if bounds.Contains(be.X, be.Y) && len(b.items) > 0 {
				if b.popupOpen {
					b.closePopup()
				} else {
					b.openPopup()
				}
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !b.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			b.moveCurrentIndex(-1)
			return true
		case sdl.K_DOWN:
			b.moveCurrentIndex(1)
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER, sdl.K_SPACE:
			b.openPopup()
			return true
		case sdl.K_ESCAPE:
			b.closePopup()
			return true
		}
	}
	return false
}

func (b *QComboBox) handlePopupEvent(event *sdl.Event, windowBounds QRect) bool {
	if !b.popupOpen || !b.Enabled {
		return false
	}
	popup := b.popupBounds(windowBounds)
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		if popup.Contains(me.X, me.Y) {
			b.hoveredIndex = b.itemIndexAt(me.X, me.Y, popup)
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if popup.Contains(be.X, be.Y) {
			b.pressedIndex = b.itemIndexAt(be.X, be.Y, popup)
			return true
		}
		if b.GetBounds().Contains(be.X, be.Y) {
			b.closePopup()
			return true
		}
		b.closePopup()
		return true

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if b.pressedIndex >= 0 {
				index := b.itemIndexAt(be.X, be.Y, popup)
				if index == b.pressedIndex {
					b.activateIndex(index)
				} else {
					b.closePopup()
				}
				b.pressedIndex = -1
				return true
			}
			return popup.Contains(be.X, be.Y)
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if popup.Contains(we.MouseX, we.MouseY) {
			delta := int(we.Y)
			if delta == 0 && we.Y != 0 {
				if we.Y > 0 {
					delta = 1
				} else {
					delta = -1
				}
			}
			b.firstVisible = clampInt(b.firstVisible-delta, 0, max(len(b.items)-b.popupRowCapacity(popup), 0))
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !b.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			b.moveHoveredIndex(-1, windowBounds)
			return true
		case sdl.K_DOWN:
			b.moveHoveredIndex(1, windowBounds)
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER, sdl.K_SPACE:
			if b.hoveredIndex >= 0 {
				b.activateIndex(b.hoveredIndex)
			} else {
				b.closePopup()
			}
			return true
		case sdl.K_ESCAPE:
			b.closePopup()
			return true
		}
	}
	return false
}
func (b *QComboBox) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	background := palette.button
	border := palette.buttonBorder
	textColor := palette.text
	if b.hovered || b.popupOpen || b.focused {
		border = palette.accent
	}
	if b.hovered || b.popupOpen {
		background = palette.buttonHover
	}
	if b.pressed {
		background = palette.buttonPressed
	}
	if !b.Enabled {
		background = palette.disabledSurface
		border = palette.border
		textColor = palette.disabledText
	}
	if b.hasBackgroundColor {
		background = b.backgroundColor
	}
	if b.hasTextColor {
		textColor = b.textColor
	}

	rect := sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}
	drawSoftRoundedRect(renderer, rect, background, border)

	// 展開中・フォーカス時は2px枠線で強調
	if b.Enabled && (b.popupOpen || b.focused) && bounds.W > 4 && bounds.H > 4 {
		renderer.SetDrawColor(border.R, border.G, border.B, border.A)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if b.Enabled && !b.pressed && bounds.H > 3 {
		hl := palette.buttonHighlight
		renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
		renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
	}

	// 右端の区切り線とシェブロン矢印（太線）
	arrowX := bounds.X + bounds.W - comboBoxArrowWidth
	if bounds.W > comboBoxArrowWidth+12 {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 110)
		renderer.RenderLine(arrowX, bounds.Y+5, arrowX, bounds.Y+bounds.H-5)
		renderer.SetDrawBlendMode(prevMode)
	}

	arrowColor := textColor
	if b.Enabled && (b.hovered || b.popupOpen) {
		arrowColor = palette.accent
	}
	renderer.SetDrawColor(arrowColor.R, arrowColor.G, arrowColor.B, arrowColor.A)

	cx := arrowX + comboBoxArrowWidth/2
	cy := bounds.Y + bounds.H/2
	if b.popupOpen {
		renderer.RenderLine(cx-4.5, cy+2, cx, cy-2.5)
		renderer.RenderLine(cx-4.5, cy+3, cx, cy-1.5)
		renderer.RenderLine(cx, cy-2.5, cx+4.5, cy+2)
		renderer.RenderLine(cx, cy-1.5, cx+4.5, cy+3)
	} else {
		renderer.RenderLine(cx-4.5, cy-2, cx, cy+2.5)
		renderer.RenderLine(cx-4.5, cy-1, cx, cy+3.5)
		renderer.RenderLine(cx, cy+2.5, cx+4.5, cy-2)
		renderer.RenderLine(cx, cy+3.5, cx+4.5, cy-1)
	}

	// 選択中テキスト描画
	if font := b.ResolveFont(); font != nil {
		const padLeft float32 = 10
		availW := max(bounds.W-comboBoxArrowWidth-padLeft-6, 0)
		if availW <= 0 {
			return
		}
		text := ElideTextTTF(font, b.CurrentText(), availW)
		_, textHeight := MeasureText(font, text)
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(bounds.X + padLeft),
			Y: int32(bounds.Y),
			W: int32(availW),
			H: int32(bounds.H),
		})
		RenderText(renderer, font, text, bounds.X+padLeft, bounds.Y+(bounds.H-textHeight)/2, textColor)
		restoreClip(renderer, prevClip)
	}
}

func (b *QComboBox) drawPopup(renderer *sdl.Renderer, windowBounds QRect) {
	popup := b.popupBounds(windowBounds)
	if popup.W <= 0 || popup.H <= 0 {
		return
	}
	if b.hoveredIndex >= 0 {
		b.ensureItemVisible(b.hoveredIndex, windowBounds)
	}
	palette := currentPalette()
	background := palette.menu
	if b.hasBackgroundColor {
		background = b.backgroundColor
	}

	// ドロップシャドウとポップアップ本体枠
	drawMenuShadow(renderer, popup)

	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(&sdl.FRect{X: popup.X, Y: popup.Y, W: popup.W, H: popup.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, palette.menuBorder.A)
	renderer.RenderRect(&sdl.FRect{X: popup.X, Y: popup.Y, W: popup.W, H: popup.H})

	font := b.ResolveFont()
	if font == nil {
		return
	}
	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(popup.X + 1),
		Y: int32(popup.Y + 1),
		W: int32(popup.W - 2),
		H: int32(popup.H - 2),
	})

	visibleCount := b.visibleItemCount(popup)
	hasScrollbar := len(b.items) > visibleCount
	itemRightPad := float32(4)
	if hasScrollbar {
		itemRightPad = 12
	}

	for row := 0; row < visibleCount; row++ {
		index := b.firstVisible + row
		itemY := popup.Y + comboBoxPopupPadY + float32(row)*comboBoxItemHeight
		itemRect := sdl.FRect{
			X: popup.X + 4,
			Y: itemY + 1,
			W: max(popup.W-4-itemRightPad, 0),
			H: comboBoxItemHeight - 2,
		}

		if index == b.hoveredIndex {
			drawSoftRoundedRect(renderer, itemRect, palette.menuHover, palette.accent)
		} else if index == b.currentIndex {
			drawSoftRoundedRect(renderer, itemRect, palette.selection, palette.accent)
		}

		// 現在選択中の項目には左端にチェックマークを描画
		if index == b.currentIndex {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
			cx := popup.X + 10
			cy := itemY + comboBoxItemHeight/2
			renderer.RenderLine(cx, cy, cx+3.5, cy+3.5)
			renderer.RenderLine(cx+1, cy, cx+4.5, cy+3.5)
			renderer.RenderLine(cx+3.5, cy+3.5, cx+10, cy-4.5)
			renderer.RenderLine(cx+4.5, cy+3.5, cx+11, cy-4.5)
		}

		textColor := palette.text
		if b.hasTextColor {
			textColor = b.textColor
		}
		textX := popup.X + 26
		textAvailW := max(popup.W-26-itemRightPad-4, 0)
		text := ElideTextTTF(font, b.items[index], textAvailW)
		_, textHeight := MeasureText(font, text)
		RenderText(renderer, font, text, textX, itemY+(comboBoxItemHeight-textHeight)/2, textColor)
	}

	// スクロールが必要な場合のスリムスクロールバー
	if hasScrollbar && visibleCount > 0 {
		trackX := popup.X + popup.W - 8
		trackY := popup.Y + comboBoxPopupPadY
		trackH := max(popup.H-comboBoxPopupPadY*2, 0)
		thumbH := max(trackH*(float32(visibleCount)/float32(len(b.items))), 16)
		maxFirst := max(len(b.items)-visibleCount, 1)
		thumbY := trackY + (trackH-thumbH)*(float32(b.firstVisible)/float32(maxFirst))

		renderer.SetDrawColor(palette.scrollbar.R, palette.scrollbar.G, palette.scrollbar.B, palette.scrollbar.A)
		renderer.RenderFillRect(&sdl.FRect{X: trackX, Y: thumbY, W: 4, H: thumbH})
	}

	restoreClip(renderer, prevClip)
}

func (b *QComboBox) openPopup() {
	if len(b.items) == 0 {
		return
	}
	b.popupOpen = true
	b.hoveredIndex = b.currentIndex
	if b.hoveredIndex < 0 {
		b.hoveredIndex = 0
	}
}

func (b *QComboBox) closePopup() {
	b.popupOpen = false
	b.pressedIndex = -1
	b.hoveredIndex = -1
}

func (b *QComboBox) activateIndex(index int) {
	if index < 0 || index >= len(b.items) {
		b.closePopup()
		return
	}
	b.setCurrentIndex(index)
	b.Activated.Emit(index)
	b.closePopup()
}

func (b *QComboBox) moveCurrentIndex(delta int) {
	if len(b.items) == 0 {
		return
	}
	index := b.currentIndex + delta
	b.setCurrentIndex(clampInt(index, 0, len(b.items)-1))
}

func (b *QComboBox) moveHoveredIndex(delta int, windowBounds QRect) {
	if len(b.items) == 0 {
		return
	}
	index := b.hoveredIndex
	if index < 0 {
		index = b.currentIndex
	}
	b.hoveredIndex = clampInt(index+delta, 0, len(b.items)-1)
	b.ensureItemVisible(b.hoveredIndex, windowBounds)
}

func (b *QComboBox) ensureItemVisible(index int, windowBounds QRect) {
	popup := b.popupBounds(windowBounds)
	capacity := b.popupRowCapacity(popup)
	if capacity <= 0 {
		return
	}
	if index < b.firstVisible {
		b.firstVisible = index
	} else if index >= b.firstVisible+capacity {
		b.firstVisible = index - capacity + 1
	}
	b.firstVisible = clampInt(b.firstVisible, 0, max(len(b.items)-capacity, 0))
}

func (b *QComboBox) popupBounds(windowBounds QRect) QRect {
	if !b.popupOpen || len(b.items) == 0 || windowBounds.W <= 0 || windowBounds.H <= 0 {
		return QRect{}
	}
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return QRect{}
	}
	desiredRows := min(len(b.items), comboBoxMaxItemCount)
	desiredHeight := float32(desiredRows)*comboBoxItemHeight + comboBoxPopupPadY*2
	belowSpace := windowBounds.Y + windowBounds.H - (bounds.Y + bounds.H)
	aboveSpace := bounds.Y - windowBounds.Y
	openBelow := belowSpace >= desiredHeight || belowSpace >= aboveSpace
	availableSpace := belowSpace
	y := bounds.Y + bounds.H + 2
	if !openBelow {
		availableSpace = aboveSpace
	}
	visibleRows := min(desiredRows, int(max(availableSpace-comboBoxPopupPadY*2-2, 0)/comboBoxItemHeight))
	if visibleRows <= 0 {
		return QRect{}
	}
	height := float32(visibleRows)*comboBoxItemHeight + comboBoxPopupPadY*2
	if !openBelow {
		y = bounds.Y - height - 2
	}
	width := min(bounds.W, windowBounds.W)
	x := clampFloat32(bounds.X, windowBounds.X, windowBounds.X+windowBounds.W-width)
	return QRect{X: x, Y: y, W: width, H: height}
}

func (b *QComboBox) visibleItemCount(popup QRect) int {
	capacity := b.popupRowCapacity(popup)
	if capacity <= 0 || b.firstVisible >= len(b.items) {
		return 0
	}
	return min(capacity, len(b.items)-b.firstVisible)
}

func (b *QComboBox) popupRowCapacity(popup QRect) int {
	if popup.H <= comboBoxPopupPadY*2 {
		return 0
	}
	return int((popup.H - comboBoxPopupPadY*2) / comboBoxItemHeight)
}

func (b *QComboBox) itemIndexAt(x, y float32, popup QRect) int {
	row := int((y - popup.Y - comboBoxPopupPadY) / comboBoxItemHeight)
	if row < 0 || row >= b.visibleItemCount(popup) {
		return -1
	}
	return b.firstVisible + row
}

func clampFloat32(value, minValue, maxValue float32) float32 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}
