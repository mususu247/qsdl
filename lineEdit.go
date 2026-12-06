package qsdl

import (
	"math"
	"strings"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

// QEchoMode) は QLineEdit のテキスト表示モードです。
type QEchoMode int
type QLineEditActionPosition int

const (
	Normal             = iota
	NoEcho             = iota
	Password           = iota
	PasswordEchoOnEdit = iota
)

const (
	QLineEditLeadingPosition  QLineEditActionPosition = iota // 入力欄の左端
	QLineEditTrailingPosition                                // 入力欄の右端
)

const passwordEchoOnEditDelay = time.Second

type lineEditActionEntry struct {
	action   *QAction
	position QLineEditActionPosition
	bounds   QRect
	hovered  bool
	pressed  bool
}

type QLineEdit struct {
	QBaseWidget
	PlaceholderText    string
	Enabled            bool
	ReadOnly           bool
	Alignment          QAlignment
	clearButtonEnabled bool
	maxLength          int16
	echoMode           QEchoMode
	echoRevealUntil    []time.Time
	actions            []*lineEditActionEntry

	focused            bool
	hovered            bool
	clearButtonHovered bool
	clearButtonPressed bool
	runes              []rune
	cursorPos          int
	selAnchor          int
	draggingText       bool
	editingText        string
	editingStart       int32
	editingLength      int32
	scrollX            float32
	inputWindowID      sdl.WindowID
	hasInputWindow     bool

	TextChanged   QSignal[string]
	ReturnPressed QSignal[struct{}]
}

func NewQLineEdit(placeholder string) *QLineEdit {
	return &QLineEdit{
		PlaceholderText: placeholder,
		Enabled:         true,
		Alignment:       AlignLeft | AlignVCenter,
		maxLength:       32767,
		echoRevealUntil: []time.Time{},
		runes:           []rune{},
		selAnchor:       -1,
	}
}

func (e *QLineEdit) Text() string {
	return string(e.runes)
}

// SetAlignment はテキストの水平方向の配置を指定します。
func (e *QLineEdit) SetAlignment(align QAlignment) {
	e.Alignment = align
}

// SetClearButtonEnabled はテキストクリアボタンの表示を切り替えます。
func (e *QLineEdit) SetClearButtonEnabled(enabled bool) {
	e.clearButtonEnabled = enabled
	if !enabled {
		e.clearButtonHovered = false
		e.clearButtonPressed = false
	}
}

func (e *QLineEdit) hasClearButton() bool {
	return e.clearButtonEnabled && len(e.runes) > 0
}

func (e *QLineEdit) clearButtonBounds(bounds QRect) QRect {
	const padX float32 = 10
	const size float32 = 16
	return QRect{
		X: bounds.X + bounds.W - padX - size,
		Y: bounds.Y + (bounds.H-size)/2,
		W: size,
		H: size,
	}
}

// SetEchoMode は入力文字列の表示方法を指定します。
func (e *QLineEdit) SetEchoMode(mode QEchoMode) {
	e.echoMode = mode
	e.scrollX = 0
	e.echoRevealUntil = make([]time.Time, len(e.runes))
}

func (e *QLineEdit) displayText(text string, start int) string {
	runes := []rune(text)
	switch e.echoMode {
	case NoEcho:
		return ""
	case Password:
		return strings.Repeat("*", len(runes))
	case PasswordEchoOnEdit:
		now := time.Now()
		for i := range runes {
			pos := start + i
			if start < 0 || pos >= len(e.echoRevealUntil) || !now.Before(e.echoRevealUntil[pos]) {
				runes[i] = '*'
			}
		}
		return string(runes)
	default:
		return text
	}
}

func (e *QLineEdit) clearEchoReveal() {
	e.echoRevealUntil = make([]time.Time, len(e.runes))
}

func (e *QLineEdit) SetText(text string) {
	e.runes = []rune(text)
	if len(e.runes) > int(e.maxLength) {
		e.runes = e.runes[:e.maxLength]
	}
	e.cursorPos = len(e.runes)
	e.selAnchor = -1
	e.editingText = ""
	e.clearEchoReveal()
	e.TextChanged.Emit(e.Text())
}

// SetPlaceholderText は未入力時に表示するプレースホルダー文字列を設定します。
func (e *QLineEdit) SetPlaceholderText(text string) {
	e.PlaceholderText = text
}

// SetMaxLength は入力可能な文字数の上限を指定します。
func (e *QLineEdit) SetMaxLength(maxLength int16) {
	if maxLength < 0 {
		maxLength = 0
	}
	e.maxLength = maxLength
	if len(e.runes) > int(e.maxLength) {
		e.runes = e.runes[:e.maxLength]
		e.cursorPos = min(e.cursorPos, len(e.runes))
		if e.selAnchor > len(e.runes) {
			e.selAnchor = len(e.runes)
		}
		if e.selAnchor == e.cursorPos {
			e.selAnchor = -1
		}
		e.clearEchoReveal()
		e.TextChanged.Emit(e.Text())
	}
}

// SetReadOnly はテキストの編集可否を切り替えます
func (e *QLineEdit) SetReadOnly(readOnly bool) {
	e.ReadOnly = readOnly
	if readOnly {
		e.editingText = ""
		e.editingStart = 0
		e.editingLength = 0
		if app := QApp(); app != nil && e.hasInputWindow {
			if win := app.WindowByID(e.inputWindowID); win != nil {
				win.StopTextInput()
			}
		}
		return
	}

	if e.focused && e.Enabled && e.hasInputWindow {
		if app := QApp(); app != nil {
			if win := app.WindowByID(e.inputWindowID); win != nil {
				b := e.GetBounds()
				area := &sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)}
				win.StartTextInput(area)
			}
		}
	}
}

func (e *QLineEdit) SetFocus(focused bool, winID sdl.WindowID) {
	if e.focused == focused {
		if focused {
			e.inputWindowID = winID
			e.hasInputWindow = true
		}
		return
	}
	e.focused = focused
	e.inputWindowID = winID
	e.hasInputWindow = focused
	if !focused {
		e.clearEchoReveal()
	}

	if app := QApp(); app != nil {
		if win := app.WindowByID(winID); win != nil {
			if focused && e.Enabled && !e.ReadOnly {
				b := e.GetBounds()
				area := &sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)}
				win.StartTextInput(area)
			} else {
				e.editingText = ""
				e.selAnchor = -1
				win.StopTextInput()
			}
		}
	}
}

func (e *QLineEdit) hasSelection() bool {
	return e.selAnchor >= 0 && e.selAnchor != e.cursorPos
}

func (e *QLineEdit) selectionRange() (int, int) {
	if !e.hasSelection() {
		return e.cursorPos, e.cursorPos
	}
	if e.selAnchor < e.cursorPos {
		return e.selAnchor, e.cursorPos
	}
	return e.cursorPos, e.selAnchor
}

func (e *QLineEdit) deleteSelection() {
	if !e.hasSelection() {
		return
	}
	s, end := e.selectionRange()
	e.runes = append(e.runes[:s], e.runes[end:]...)
	e.cursorPos = s
	e.selAnchor = -1
	e.clearEchoReveal()
}

func (e *QLineEdit) insertRunesAtCursor(ins []rune) {
	if e.hasSelection() {
		e.deleteSelection()
	}
	available := int(e.maxLength) - len(e.runes)
	if available <= 0 {
		ins = nil
	} else if len(ins) > available {
		ins = ins[:available]
	}
	if len(ins) == 0 {
		return
	}
	newRunes := make([]rune, 0, len(e.runes)+len(ins))
	newRunes = append(newRunes, e.runes[:e.cursorPos]...)
	newRunes = append(newRunes, ins...)
	newRunes = append(newRunes, e.runes[e.cursorPos:]...)
	e.runes = newRunes
	e.cursorPos += len(ins)
	if len(e.echoRevealUntil) != len(e.runes)-len(ins) {
		e.echoRevealUntil = make([]time.Time, len(e.runes)-len(ins))
	}
	revealUntil := time.Time{}
	if e.echoMode == NoEcho {
		revealUntil = time.Now().Add(passwordEchoOnEditDelay)
	}
	newEchoRevealUntil := make([]time.Time, len(e.runes))
	copy(newEchoRevealUntil, e.echoRevealUntil[:e.cursorPos-len(ins)])
	for i := e.cursorPos - len(ins); i < e.cursorPos; i++ {
		newEchoRevealUntil[i] = revealUntil
	}
	copy(newEchoRevealUntil[e.cursorPos:], e.echoRevealUntil[e.cursorPos-len(ins):])
	e.echoRevealUntil = newEchoRevealUntil
	e.TextChanged.Emit(e.Text())
}

func (e *QLineEdit) HandleEvent(event *sdl.Event) bool {
	if !e.Enabled {
		return false
	}

	bounds := e.GetBounds()
	font := e.ResolveFont()
	const padX float32 = 10.0

	leftInset, _ := e.updateActionRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		e.hovered = bounds.Contains(me.X, me.Y)
		e.clearButtonHovered = e.hasClearButton() && e.clearButtonBounds(bounds).Contains(me.X, me.Y)
		for _, entry := range e.actions {
			entry.hovered = entry.action.Visible && entry.action.Enabled && entry.bounds.Contains(me.X, me.Y)
		}
		if e.draggingText && e.focused && e.editingText == "" {
			textStartX := bounds.X + leftInset - e.scrollX
			e.cursorPos = e.findClosestCursorPos(font, textStartX, me.X)
			return true
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			e.clearButtonPressed = false
			// 埋め込みアクションのクリック判定
			for _, entry := range e.actions {
				if entry.action.Visible && entry.action.Enabled && entry.bounds.Contains(be.X, be.Y) {
					if !e.focused {
						e.SetFocus(true, be.WindowID)
					}
					entry.pressed = true
					e.draggingText = false
					return true
				}
			}

			if e.hasClearButton() && e.clearButtonBounds(bounds).Contains(be.X, be.Y) {
				if !e.focused {
					e.SetFocus(true, be.WindowID)
				}
				e.clearButtonPressed = true
				e.draggingText = false
				return true
			}
			if bounds.Contains(be.X, be.Y) {
				if !e.focused {
					e.SetFocus(true, be.WindowID)
				}
				if e.editingText == "" {
					textStartX := bounds.X + padX - e.scrollX
					pos := e.findClosestCursorPos(font, textStartX, be.X)
					e.cursorPos = pos
					e.selAnchor = pos
					e.draggingText = true
				}
				return true
			} else {
				e.SetFocus(false, be.WindowID)
			}
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			be := event.MouseButtonEvent()

			// 1. 埋め込みアクションボタンのリリース判定
			for _, entry := range e.actions {
				if entry.pressed {
					entry.pressed = false
					if entry.action.Visible && entry.action.Enabled && entry.bounds.Contains(be.X, be.Y) {
						entry.action.Trigger()
					}
					return true
				}
			}

			// 2. クリアボタンのリリース判定
			if e.clearButtonPressed {
				e.clearButtonPressed = false
				if e.hasClearButton() && e.clearButtonBounds(bounds).Contains(be.X, be.Y) {
					e.SetText("")
					e.editingStart = 0
					e.editingLength = 0
					e.scrollX = 0
				}
				return true
			}

			// 3. テキスト範囲選択ドラッグの終了
			if e.draggingText {
				e.draggingText = false
				if e.selAnchor == e.cursorPos {
					e.selAnchor = -1
				}
				return true
			}
		}
		return false
	}

	if !e.focused {
		return false
	}

	switch event.Type {
	case sdl.EVENT_TEXT_EDITING:
		if e.ReadOnly {
			return false
		}
		ee := event.TextEditingEvent()
		if e.hasSelection() && ee.Text != "" {
			e.deleteSelection()
			e.TextChanged.Emit(e.Text())
		}
		e.editingText = ee.Text
		e.editingStart = ee.Start
		e.editingLength = ee.Length
		return true

	case sdl.EVENT_TEXT_INPUT:
		if e.ReadOnly {
			return false
		}
		te := event.TextInputEvent()
		e.editingText = ""
		e.editingStart = 0
		e.editingLength = 0
		e.insertRunesAtCursor([]rune(te.Text))
		return true

	case sdl.EVENT_KEY_DOWN:
		if e.editingText != "" {
			return true
		}
		ke := event.KeyboardEvent()
		ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
		shift := (ke.Mod & sdl.KMOD_SHIFT) != 0

		if ctrl {
			switch ke.Key {
			case sdl.K_A:
				if len(e.runes) > 0 {
					e.selAnchor = 0
					e.cursorPos = len(e.runes)
				}
			case sdl.K_C:
				if e.echoMode == Normal && e.hasSelection() {
					s, end := e.selectionRange()
					sdl.SetClipboardText(string(e.runes[s:end]))
				}
			case sdl.K_X:
				if !e.ReadOnly && e.echoMode == Normal && e.hasSelection() {
					s, end := e.selectionRange()
					sdl.SetClipboardText(string(e.runes[s:end]))
					e.deleteSelection()
					e.TextChanged.Emit(e.Text())
				}
			case sdl.K_V:
				if !e.ReadOnly {
					if clip, err := sdl.GetClipboardText(); err == nil && clip != "" {
						clean := strings.ReplaceAll(clip, "\r\n", "")
						clean = strings.ReplaceAll(clean, "\n", "")
						e.insertRunesAtCursor([]rune(clean))
					}
				}
			}
			return true
		}

		updateAnchor := func() {
			if shift {
				if e.selAnchor < 0 {
					e.selAnchor = e.cursorPos
				}
			} else {
				e.selAnchor = -1
			}
		}

		switch ke.Key {
		case sdl.K_LEFT:
			if !shift && e.hasSelection() {
				s, _ := e.selectionRange()
				e.cursorPos = s
				e.selAnchor = -1
			} else if e.cursorPos > 0 {
				updateAnchor()
				e.cursorPos--
			}
			return true

		case sdl.K_RIGHT:
			if !shift && e.hasSelection() {
				_, end := e.selectionRange()
				e.cursorPos = end
				e.selAnchor = -1
			} else if e.cursorPos < len(e.runes) {
				updateAnchor()
				e.cursorPos++
			}
			return true

		case sdl.K_HOME:
			updateAnchor()
			e.cursorPos = 0
			return true

		case sdl.K_END:
			updateAnchor()
			e.cursorPos = len(e.runes)
			return true

		case sdl.K_BACKSPACE:
			if !e.ReadOnly {
				if e.hasSelection() {
					e.deleteSelection()
					e.TextChanged.Emit(e.Text())
				} else if e.cursorPos > 0 {
					e.runes = append(e.runes[:e.cursorPos-1], e.runes[e.cursorPos:]...)
					e.cursorPos--
					e.clearEchoReveal()
					e.TextChanged.Emit(e.Text())
				}
			}
			return true

		case sdl.K_DELETE:
			if !e.ReadOnly {
				if e.hasSelection() {
					e.deleteSelection()
					e.TextChanged.Emit(e.Text())
				} else if e.cursorPos < len(e.runes) {
					e.runes = append(e.runes[:e.cursorPos], e.runes[e.cursorPos+1:]...)
					e.clearEchoReveal()
					e.TextChanged.Emit(e.Text())
				}
			}
			return true

		case sdl.K_RETURN, sdl.K_KP_ENTER:
			e.ReturnPressed.Emit(struct{}{})
			return true
		}
	}

	return false
}

func (e *QLineEdit) Draw(renderer *sdl.Renderer) {
	bounds := e.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	// 1. 背景色
	background := palette.disabledSurface
	if e.Enabled {
		background = palette.surface
	}
	if e.hasBackgroundColor {
		background = e.backgroundColor
	}
	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(rect)

	// 2. 枠線
	if e.focused && e.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(rect)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if e.hovered && e.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(rect)
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(rect)
	}

	if e.hasClearButton() {
		buttonBounds := e.clearButtonBounds(bounds)
		if e.clearButtonHovered {
			renderer.SetDrawColor(palette.buttonHover.R, palette.buttonHover.G, palette.buttonHover.B, palette.buttonHover.A)
			renderer.RenderFillRect(&sdl.FRect{X: buttonBounds.X, Y: buttonBounds.Y, W: buttonBounds.W, H: buttonBounds.H})
		}
		if !e.Enabled {
			renderer.SetDrawColor(palette.disabledText.R, palette.disabledText.G, palette.disabledText.B, palette.disabledText.A)
		} else if e.clearButtonPressed {
			renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, palette.text.A)
		} else {
			renderer.SetDrawColor(palette.disabledText.R, palette.disabledText.G, palette.disabledText.B, palette.disabledText.A)
		}
		renderer.RenderLine(buttonBounds.X+5, buttonBounds.Y+5, buttonBounds.X+11, buttonBounds.Y+11)
		renderer.RenderLine(buttonBounds.X+11, buttonBounds.Y+5, buttonBounds.X+5, buttonBounds.Y+11)
	}

	font := e.ResolveFont()
	if font == nil {
		return
	}

	const padX float32 = 10.0
	leftInset, rightInset := e.updateActionRects(bounds)
	innerW := bounds.W - leftInset - rightInset
	if innerW <= 0 {
		return
	}

	// 埋め込みアクションボタンの描画（必ず font := e.ResolveFont() より後に書く）
	for _, entry := range e.actions {
		act := entry.action
		if act == nil || !act.Visible || entry.bounds.W <= 0 || entry.bounds.H <= 0 {
			continue
		}
		r := sdl.FRect{X: entry.bounds.X, Y: entry.bounds.Y, W: entry.bounds.W, H: entry.bounds.H}
		isChecked := act.Checkable && act.Checked

		if entry.pressed && act.Enabled {
			drawSoftRoundedRect(renderer, r, palette.buttonPressed, palette.accent)
		} else if isChecked && act.Enabled {
			drawSoftRoundedRect(renderer, r, palette.buttonChecked, palette.accent)
		} else if entry.hovered && act.Enabled {
			drawSoftRoundedRect(renderer, r, palette.buttonHover, palette.border)
		}

		tc := palette.placeholder
		if !act.Enabled || !e.Enabled {
			tc = palette.disabledText
		} else if isChecked {
			tc = palette.accent
		} else if entry.hovered {
			tc = palette.text
		}
		tw, th := MeasureText(font, act.Text)
		RenderText(renderer, font, act.Text, r.X+(r.W-tw)/2, r.Y+(r.H-th)/2, tc)
	}

	fontH := float32(font.Height())
	textY := bounds.Y + (bounds.H-fontH)/2

	// 3. 横スクロール位置（scrollX）の計算
	beforeText := e.displayText(string(e.runes[:e.cursorPos]), 0)
	beforeWidth, _ := MeasureText(font, beforeText)
	editingText := e.editingText
	if e.echoMode == NoEcho || e.echoMode == Password {
		editingText = e.displayText(editingText, -1)
	}
	editingWidth, _ := MeasureText(font, editingText)
	caretXRel := beforeWidth + editingWidth

	contentWidth, _ := MeasureText(font, e.displayText(string(e.runes), 0))
	contentWidth += editingWidth
	isPlaceholder := len(e.runes) == 0 && e.editingText == "" && !e.focused
	if isPlaceholder {
		contentWidth, _ = MeasureText(font, e.PlaceholderText)
	}

	if contentWidth <= innerW {
		e.scrollX = 0
	} else if caretXRel-e.scrollX > innerW {
		e.scrollX = caretXRel - innerW
	} else if beforeWidth-e.scrollX < 0 {
		e.scrollX = beforeWidth
	}
	if len(e.runes) == 0 && e.editingText == "" {
		e.scrollX = 0
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + leftInset - 2),
		Y: int32(bounds.Y + 2),
		W: int32(innerW + 4),
		H: int32(bounds.H - 4),
	})

	alignmentOffset := float32(0)
	if contentWidth <= innerW {
		switch {
		case e.Alignment&AlignHCenter != 0:
			alignmentOffset = (innerW - contentWidth) / 2
		case e.Alignment&AlignRight != 0:
			alignmentOffset = innerW - contentWidth
		}
	}
	baseX := bounds.X + leftInset + alignmentOffset - e.scrollX

	// プレースホルダー
	if isPlaceholder {
		RenderText(renderer, font, e.PlaceholderText, baseX, textY, palette.placeholder)
		restoreClip(renderer, prevClip)
		return
	}

	// 選択範囲ハイライト
	if e.focused && e.hasSelection() {
		s, end := e.selectionRange()
		selStartW, _ := MeasureText(font, e.displayText(string(e.runes[:s]), 0))
		selEndW, _ := MeasureText(font, e.displayText(string(e.runes[:end]), 0))
		selRect := &sdl.FRect{
			X: baseX + selStartW,
			Y: textY,
			W: selEndW - selStartW,
			H: fontH,
		}
		renderer.SetDrawColor(palette.selection.R, palette.selection.G, palette.selection.B, palette.selection.A)
		renderer.RenderFillRect(selRect)
	}

	textColor := palette.text
	if !e.Enabled {
		textColor = palette.disabledText
	}
	if e.hasTextColor {
		textColor = e.textColor
	}

	// 4. カーソル前の確定テキスト描画
	RenderText(renderer, font, beforeText, baseX, textY, textColor)
	insertStartX := baseX + beforeWidth
	currentX := insertStartX

	if !e.Enabled {
		textColor = palette.disabledText
	}
	if e.hasTextColor {
		textColor = e.textColor
	}

	// 選択範囲がある場合（IME変換中でない時）は、選択部分だけ青背景＋反転文字色で描画
	if e.focused && e.hasSelection() && e.editingText == "" {
		s, end := e.selectionRange()
		preStr := string(e.runes[:s])
		selStr := string(e.runes[s:end])
		postStr := string(e.runes[end:])

		preW, _ := MeasureText(font, preStr)
		selW, _ := MeasureText(font, selStr)

		// 選択背景（濃いアクセント色）
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
		renderer.RenderFillRect(&sdl.FRect{
			X: baseX + preW,
			Y: textY,
			W: selW,
			H: fontH,
		})

		RenderText(renderer, font, preStr, baseX, textY, textColor)
		RenderText(renderer, font, selStr, baseX+preW, textY, selectionTextColor())
		RenderText(renderer, font, postStr, baseX+preW+selW, textY, textColor)

		// 点滅カーソル
		if !e.ReadOnly && (sdl.Ticks()/500)%2 == 0 {
			caretX := baseX + beforeWidth
			renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, 255)
			renderer.RenderLine(caretX, textY+2, caretX, textY+fontH-2)
		}

		restoreClip(renderer, prevClip)
		return
	}

	// 5. 変換中テキストのスペース確保とインライン描画
	cursorOffsetPx := int32(0)
	if e.focused && e.editingText != "" {
		// 変換中文字列をインライン描画（OSポップアップが出ない環境でも見えるように）
		RenderText(renderer, font, editingText, currentX, textY, palette.imeText)
		lineY := textY + fontH - 2

		// 下線と文節強調
		accent := palette.accent
		accent.A = 160
		renderer.SetDrawColor(accent.R, accent.G, accent.B, accent.A)
		renderer.RenderLine(currentX, lineY, currentX+editingWidth, lineY)

		editRunes := []rune(editingText)
		sIdx := clampInt(int(e.editingStart), 0, len(editRunes))
		eIdx := clampInt(int(e.editingStart+e.editingLength), sIdx, len(editRunes))
		preW, _ := MeasureText(font, string(editRunes[:sIdx]))
		selW, _ := MeasureText(font, string(editRunes[sIdx:eIdx]))
		cursorOffsetPx = int32(preW)

		if selW > 0 {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
			renderer.RenderLine(currentX+preW, lineY-1, currentX+preW+selW, lineY-1)
			renderer.RenderLine(currentX+preW, lineY, currentX+preW+selW, lineY)
		}

		// 後ろの確定文字を変換文字の右端まで押し出す
		currentX += editingWidth
	} else if e.focused && !e.ReadOnly && e.echoMode != NoEcho {
		if (sdl.Ticks()/500)%2 == 0 {
			renderer.SetDrawColor(textColor.R, textColor.G, textColor.B, textColor.A)
			renderer.RenderLine(currentX, textY+2, currentX, textY+fontH-2)
		}
	}

	// 6. カーソル後の確定テキスト描画（変換中スペースのすぐ右隣に配置される）
	afterText := e.displayText(string(e.runes[e.cursorPos:]), e.cursorPos)
	RenderText(renderer, font, afterText, currentX, textY, textColor)

	restoreClip(renderer, prevClip)

	// 7. OSのIMEウィンドウ位置を「挿入開始位置（insertStartX, textY）」にぴったり合わせる
	if e.focused && e.Enabled && !e.ReadOnly {
		imeX := insertStartX
		if imeX < bounds.X+padX {
			imeX = bounds.X + padX
		}
		area := &sdl.Rect{
			X: int32(imeX),
			Y: int32(textY),
			W: int32(editingWidth + 20),
			H: int32(fontH),
		}
		if app := QApp(); app != nil {
			for _, win := range app.windows {
				if win.visible && win.sdlWindow != nil {
					win.sdlWindow.SetTextInputArea(area, cursorOffsetPx)
				}
			}
		}
	}
}

func (e *QLineEdit) findClosestCursorPos(font *ttf.Font, baseX, clickX float32) int {
	if font == nil || clickX <= baseX || len(e.runes) == 0 {
		return 0
	}
	bestPos := 0
	minDiff := math.Abs(float64(clickX - baseX))
	for i := 1; i <= len(e.runes); i++ {
		w, _ := MeasureText(font, e.displayText(string(e.runes[:i]), 0))
		diff := math.Abs(float64(clickX - (baseX + w)))
		if diff < minDiff {
			minDiff = diff
			bestPos = i
		}
	}
	return bestPos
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

// Clear は入力されているテキストをすべて消去します。
func (e *QLineEdit) Clear() {
	if len(e.runes) == 0 && e.editingText == "" {
		return
	}
	e.SetText("")
	e.editingStart = 0
	e.editingLength = 0
	e.scrollX = 0
}

// SelectAll は入力されているテキスト全体を選択状態にします。
func (e *QLineEdit) SelectAll() {
	if len(e.runes) == 0 {
		return
	}
	e.selAnchor = 0
	e.cursorPos = len(e.runes)
}

// HasSelectedText はテキストの一部または全部が選択されているかを返します。
func (e *QLineEdit) HasSelectedText() bool {
	return e.hasSelection()
}

// SelectedText は現在選択されている部分の文字列を返します（未選択時は空文字）。
func (e *QLineEdit) SelectedText() string {
	if !e.hasSelection() {
		return ""
	}
	s, end := e.selectionRange()
	return string(e.runes[s:end])
}

// AddAction は指定位置に新しいアクションボタンを追加して返します。
func (e *QLineEdit) AddAction(text string, pos QLineEditActionPosition) *QAction {
	act := NewQAction(text)
	e.AddActionObject(act, pos)
	return act
}

// AddActionObject は既存の QAction を入力欄の左端または右端に埋め込みます。
func (e *QLineEdit) AddActionObject(action *QAction, pos QLineEditActionPosition) {
	if action == nil {
		return
	}
	e.actions = append(e.actions, &lineEditActionEntry{
		action:   action,
		position: pos,
	})
}

// updateActionRects は左端・右端アクションの矩形を計算し、テキスト領域の左右インセットを返します。
func (e *QLineEdit) updateActionRects(bounds QRect) (leftInset, rightInset float32) {
	font := e.ResolveFont()
	const padEdge float32 = 6
	const gap float32 = 4
	btnH := max(bounds.H-6, 0)
	btnY := bounds.Y + (bounds.H-btnH)/2

	curL := bounds.X + padEdge
	curR := bounds.X + bounds.W - padEdge

	// 1. クリアボタンがある場合は最右端に配置
	if e.hasClearButton() {
		cb := e.clearButtonBounds(bounds)
		curR = cb.X - gap
	}

	// 2. 各アクションの配置（Trailing は右から左へ、Leading は左から右へ並べる）
	for _, entry := range e.actions {
		if entry.action == nil || !entry.action.Visible {
			entry.bounds = QRect{}
			continue
		}
		tw := float32(len([]rune(entry.action.Text))) * 8
		if font != nil {
			tw, _ = MeasureText(font, entry.action.Text)
		}
		btnW := max(tw+10, 20)

		if entry.position == QLineEditLeadingPosition {
			entry.bounds = QRect{X: curL, Y: btnY, W: btnW, H: btnH}
			curL += btnW + gap
		} else {
			entry.bounds = QRect{X: curR - btnW, Y: btnY, W: btnW, H: btnH}
			curR -= btnW + gap
		}
	}

	leftInset = max(curL-bounds.X, 10.0)
	rightInset = max((bounds.X+bounds.W)-curR, 10.0)
	return leftInset, rightInset
}
