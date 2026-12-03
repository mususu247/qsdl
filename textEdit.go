package qsdl

import (
	"math"
	"strings"
	"unicode"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

// QLineWrapMode は QTextEdit の行折返しモードです。
type QLineWrapMode int

const (
	NoWrap           QLineWrapMode = iota
	WidgetWidth                    = iota
	FixedPixelWidth                = iota
	FixedColumnWidth               = iota
)

type textLineInfo struct {
	startIdx int    // runes 配列内の開始インデックス
	endIdx   int    // runes 配列内の終了インデックス（'\n' は含まない）
	text     string // その行の文字列
}

type scrollBarMetrics struct {
	visible    bool
	trackRect  QRect
	thumbRect  QRect
	maxScrollY float32
}

// QTextEdit 構造体のフィールドにスクロールバー操作用の状態を追加
type QTextEdit struct {
	QBaseWidget
	PlaceholderText string
	Enabled         bool
	ReadOnly        bool
	maxLength       int16
	lineWrapMode    QLineWrapMode
	lineWrapWidth   int

	focused        bool
	hovered        bool
	runes          []rune
	cursorPos      int
	selAnchor      int
	draggingText   bool
	editingText    string
	editingStart   int32
	editingLength  int32
	inputWindowID  sdl.WindowID
	hasInputWindow bool

	scrollX          float32
	scrollY          float32
	manualScroll     bool    // スクロールバーやホイール操作中はカーソル追従を一時抑制
	draggingScroll   bool    // スクロールバーのつまみをドラッグ中か
	scrollDragStartY float32 // ドラッグ開始時のマウスY座標
	scrollStartVal   float32 // ドラッグ開始時の scrollY 値
	scrollHovered    bool    // スクロールバー上にマウスがあるか

	preferredX float32
	hasPrefX   bool

	TextChanged QSignal[string]
}

func NewQTextEdit(placeholder string) *QTextEdit {
	return &QTextEdit{
		PlaceholderText: placeholder,
		Enabled:         true,
		maxLength:       32767,
		lineWrapMode:    WidgetWidth,
		runes:           []rune{},
		selAnchor:       -1,
	}
}

// SetLineWrapMode は行折返しモードを指定します。
func (te *QTextEdit) SetLineWrapMode(mode QLineWrapMode) {
	te.lineWrapMode = mode
	te.scrollX = 0
	te.manualScroll = false
}

// SetLineWrapColumnOrWidth は固定幅・固定列数モードで使用する幅を指定します。
func (te *QTextEdit) SetLineWrapColumnOrWidth(width int) {
	te.lineWrapWidth = width
	te.scrollX = 0
	te.manualScroll = false
}

func (te *QTextEdit) lineWrapAvailableWidth(font *ttf.Font, widgetWidth float32) float32 {
	switch te.lineWrapMode {
	case NoWrap:
		return 0
	case FixedPixelWidth:
		return float32(te.lineWrapWidth)
	case FixedColumnWidth:
		if font == nil || te.lineWrapWidth <= 0 {
			return 0
		}
		averageWidth, _ := MeasureText(font, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
		return averageWidth / 52 * float32(te.lineWrapWidth)
	default:
		return widgetWidth
	}
}

func (te *QTextEdit) ToPlainText() string {
	return string(te.runes)
}

func (te *QTextEdit) SetPlainText(text string) {
	// 改行コードを \n に統一
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	te.runes = []rune(normalized)
	if len(te.runes) > int(te.maxLength) {
		te.runes = te.runes[:te.maxLength]
	}
	te.cursorPos = len(te.runes)
	te.selAnchor = -1
	te.editingText = ""
	te.hasPrefX = false
	te.TextChanged.Emit(te.ToPlainText())
}

// SetMaxLength は入力可能な文字数の上限を指定します。
func (te *QTextEdit) SetMaxLength(maxLength int16) {
	if maxLength < 0 {
		maxLength = 0
	}
	te.maxLength = maxLength
	if len(te.runes) > int(te.maxLength) {
		te.runes = te.runes[:te.maxLength]
		te.cursorPos = min(te.cursorPos, len(te.runes))
		if te.selAnchor > len(te.runes) {
			te.selAnchor = len(te.runes)
		}
		if te.selAnchor == te.cursorPos {
			te.selAnchor = -1
		}
		te.editingText = ""
		te.editingStart = 0
		te.editingLength = 0
		te.TextChanged.Emit(te.ToPlainText())
	}
}

// SetReadOnly はテキストの編集可否を切り替えます。
func (te *QTextEdit) SetReadOnly(readOnly bool) {
	te.ReadOnly = readOnly
	if readOnly {
		te.editingText = ""
		te.editingStart = 0
		te.editingLength = 0
		if app := QApp(); app != nil && te.hasInputWindow {
			if win := app.WindowByID(te.inputWindowID); win != nil {
				win.StopTextInput()
			}
		}
		return
	}

	if te.focused && te.Enabled && te.hasInputWindow {
		if app := QApp(); app != nil {
			if win := app.WindowByID(te.inputWindowID); win != nil {
				b := te.GetBounds()
				area := &sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)}
				win.StartTextInput(area)
			}
		}
	}
}

func (te *QTextEdit) Append(text string) {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	added := []rune(normalized)
	if len(te.runes) > 0 && te.runes[len(te.runes)-1] != '\n' {
		added = append([]rune{'\n'}, added...)
	}
	available := int(te.maxLength) - len(te.runes)
	if available < len(added) {
		added = added[:max(available, 0)]
	}
	te.runes = append(te.runes, added...)
	te.cursorPos = len(te.runes)
	te.selAnchor = -1
	te.TextChanged.Emit(te.ToPlainText())
}

func (te *QTextEdit) Clear() {
	te.SetPlainText("")
}

func (te *QTextEdit) SetFocus(focused bool, winID sdl.WindowID) {
	if te.focused == focused {
		if focused {
			te.inputWindowID = winID
			te.hasInputWindow = true
		}
		return
	}
	te.focused = focused
	te.inputWindowID = winID
	te.hasInputWindow = focused

	if app := QApp(); app != nil {
		if win := app.WindowByID(winID); win != nil {
			if focused && te.Enabled && !te.ReadOnly {
				b := te.GetBounds()
				area := &sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)}
				win.StartTextInput(area)
			} else {
				te.editingText = ""
				te.selAnchor = -1
				win.StopTextInput()
			}
		}
	}
}

func (te *QTextEdit) hasSelection() bool {
	return te.selAnchor >= 0 && te.selAnchor != te.cursorPos
}

func (te *QTextEdit) selectionRange() (int, int) {
	if !te.hasSelection() {
		return te.cursorPos, te.cursorPos
	}
	if te.selAnchor < te.cursorPos {
		return te.selAnchor, te.cursorPos
	}
	return te.cursorPos, te.selAnchor
}

func (te *QTextEdit) deleteSelection() {
	if !te.hasSelection() {
		return
	}
	s, end := te.selectionRange()
	te.runes = append(te.runes[:s], te.runes[end:]...)
	te.cursorPos = s
	te.selAnchor = -1
}

func (te *QTextEdit) insertRunesAtCursor(ins []rune) {
	if te.hasSelection() {
		te.deleteSelection()
	}
	available := int(te.maxLength) - len(te.runes)
	if available <= 0 {
		ins = nil
	} else if len(ins) > available {
		ins = ins[:available]
	}
	if len(ins) == 0 {
		return
	}
	newRunes := make([]rune, 0, len(te.runes)+len(ins))
	newRunes = append(newRunes, te.runes[:te.cursorPos]...)
	newRunes = append(newRunes, ins...)
	newRunes = append(newRunes, te.runes[te.cursorPos:]...)
	te.runes = newRunes
	te.cursorPos += len(ins)
	te.hasPrefX = false
	te.TextChanged.Emit(te.ToPlainText())
}

// buildLineInfos は改行と表示幅に基づく行情報リストを返します。
func (te *QTextEdit) buildLineInfos(font *ttf.Font, wrapWidth float32) []textLineInfo {
	var lines []textLineInfo
	appendLine := func(start, end int) {
		if font == nil || wrapWidth <= 0 {
			lines = append(lines, textLineInfo{
				startIdx: start,
				endIdx:   end,
				text:     string(te.runes[start:end]),
			})
			return
		}

		for lineStart := start; lineStart < end; {
			lineEnd := lineStart
			lastWordBoundary := -1
			for lineEnd < end {
				candidate := string(te.runes[lineStart : lineEnd+1])
				width, _ := MeasureText(font, candidate)
				if width > wrapWidth && lineEnd > lineStart {
					if lastWordBoundary > lineStart {
						lineEnd = lastWordBoundary
					}
					break
				}
				lineEnd++
				if unicode.IsSpace(te.runes[lineEnd-1]) {
					lastWordBoundary = lineEnd
				}
			}
			lines = append(lines, textLineInfo{
				startIdx: lineStart,
				endIdx:   lineEnd,
				text:     string(te.runes[lineStart:lineEnd]),
			})
			lineStart = lineEnd
		}

		if start == end {
			lines = append(lines, textLineInfo{
				startIdx: start,
				endIdx:   end,
				text:     "",
			})
		}
	}

	start := 0
	for i, r := range te.runes {
		if r == '\n' {
			appendLine(start, i)
			start = i + 1
		}
	}
	appendLine(start, len(te.runes))
	return lines
}

// locateCursorLine は指定したインデックスが何行目の何文字目にあるかを返します
func locateCursorLine(lines []textLineInfo, pos int) (lineIdx int, colRuneIdx int) {
	for i := 1; i < len(lines); i++ {
		if pos == lines[i].startIdx && lines[i-1].endIdx == pos {
			return i, 0
		}
	}
	for i, l := range lines {
		if pos >= l.startIdx && pos <= l.endIdx {
			return i, pos - l.startIdx
		}
	}
	last := len(lines) - 1
	return last, len([]rune(lines[last].text))
}

func (te *QTextEdit) HandleEvent(event *sdl.Event) bool {
	if !te.Enabled {
		return false
	}

	bounds := te.GetBounds()
	font := te.ResolveFont()
	const padX float32 = 10.0
	const padY float32 = 8.0

	wrapWidth := te.lineWrapAvailableWidth(font, bounds.W-padX*2-8)
	sb := te.calcScrollBarMetrics(font, bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		te.hovered = bounds.Contains(me.X, me.Y)
		te.scrollHovered = sb.visible && sb.trackRect.Contains(me.X, me.Y)

		// 1. スクロールバーのつまみドラッグ中
		if te.draggingScroll && sb.visible {
			movableTrackH := sb.trackRect.H - sb.thumbRect.H
			if movableTrackH > 0 {
				deltaY := me.Y - te.scrollDragStartY
				newScroll := te.scrollStartVal + (deltaY/movableTrackH)*sb.maxScrollY
				if newScroll < 0 {
					newScroll = 0
				}
				if newScroll > sb.maxScrollY {
					newScroll = sb.maxScrollY
				}
				te.scrollY = newScroll
				te.manualScroll = true
			}
			return true
		}

		// 2. テキスト範囲選択ドラッグ中
		if te.draggingText && te.focused && te.editingText == "" {
			te.cursorPos = te.findClosestCursorPos2D(font, bounds, padX, padY, wrapWidth, me.X, me.Y)
			te.hasPrefX = false
			te.manualScroll = false
			return true
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			// スクロールバー領域のクリック判定を最優先で行う
			if sb.visible && sb.trackRect.Contains(be.X, be.Y) {
				if !te.focused {
					te.SetFocus(true, be.WindowID)
				}
				if sb.thumbRect.Contains(be.X, be.Y) {
					// つまみ自体を掴んだ場合
					te.draggingScroll = true
					te.scrollDragStartY = be.Y
					te.scrollStartVal = te.scrollY
				} else {
					// トラックの空き領域をクリックした場合はクリック位置へジャンプしてそのままドラッグ可能にする
					movableTrackH := sb.trackRect.H - sb.thumbRect.H
					if movableTrackH > 0 {
						targetThumbTop := be.Y - sb.thumbRect.H/2 - sb.trackRect.Y
						ratio := targetThumbTop / movableTrackH
						if ratio < 0 {
							ratio = 0
						}
						if ratio > 1 {
							ratio = 1
						}
						te.scrollY = ratio * sb.maxScrollY
						te.manualScroll = true
						te.draggingScroll = true
						te.scrollDragStartY = be.Y
						te.scrollStartVal = te.scrollY
					}
				}
				return true
			}

			if bounds.Contains(be.X, be.Y) {
				if !te.focused {
					te.SetFocus(true, be.WindowID)
				}
				if te.editingText == "" {
					pos := te.findClosestCursorPos2D(font, bounds, padX, padY, wrapWidth, be.X, be.Y)
					te.cursorPos = pos
					te.selAnchor = pos
					te.draggingText = true
					te.hasPrefX = false
					te.manualScroll = false
				}
				return true
			} else {
				te.SetFocus(false, be.WindowID)
			}
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			if te.draggingScroll {
				te.draggingScroll = false
				return true
			}
			if te.draggingText {
				te.draggingText = false
				if te.selAnchor == te.cursorPos {
					te.selAnchor = -1
				}
				return true
			}
		}
		return false

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if te.hovered || te.focused {
			lineStep := float32(24.0)
			if font != nil {
				lineStep = float32(font.Height()+4) * 2
			}
			te.scrollY -= we.Y * lineStep
			if te.scrollY < 0 {
				te.scrollY = 0
			}
			if sb.visible && te.scrollY > sb.maxScrollY {
				te.scrollY = sb.maxScrollY
			}
			te.manualScroll = true
			return true
		}
		return false
	}

	if !te.focused {
		return false
	}

	// キーボード・文字入力時は再びカーソル位置へ自動追従させる
	switch event.Type {
	case sdl.EVENT_TEXT_EDITING:
		if te.ReadOnly {
			return false
		}
		ee := event.TextEditingEvent()
		if te.hasSelection() && ee.Text != "" {
			te.deleteSelection()
			te.TextChanged.Emit(te.ToPlainText())
		}
		te.editingText = ee.Text
		te.editingStart = ee.Start
		te.editingLength = ee.Length
		te.manualScroll = false
		return true

	case sdl.EVENT_TEXT_INPUT:
		if te.ReadOnly {
			return false
		}
		textEv := event.TextInputEvent()
		te.editingText = ""
		te.editingStart = 0
		te.editingLength = 0
		te.insertRunesAtCursor([]rune(textEv.Text))
		te.manualScroll = false
		return true

	case sdl.EVENT_KEY_DOWN:
		if te.editingText != "" {
			return true
		}
		ke := event.KeyboardEvent()
		ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
		shift := (ke.Mod & sdl.KMOD_SHIFT) != 0

		if ctrl {
			switch ke.Key {
			case sdl.K_A:
				if len(te.runes) > 0 {
					te.selAnchor = 0
					te.cursorPos = len(te.runes)
				}
			case sdl.K_C:
				if te.hasSelection() {
					s, end := te.selectionRange()
					sdl.SetClipboardText(string(te.runes[s:end]))
				}
			case sdl.K_X:
				if !te.ReadOnly && te.hasSelection() {
					s, end := te.selectionRange()
					sdl.SetClipboardText(string(te.runes[s:end]))
					te.deleteSelection()
					te.TextChanged.Emit(te.ToPlainText())
				}
			case sdl.K_V:
				if !te.ReadOnly {
					if clip, err := sdl.GetClipboardText(); err == nil && clip != "" {
						clean := strings.ReplaceAll(clip, "\r\n", "\n")
						clean = strings.ReplaceAll(clean, "\r", "\n")
						te.insertRunesAtCursor([]rune(clean))
					}
				}
			}
			return true
		}

		updateAnchor := func() {
			if shift {
				if te.selAnchor < 0 {
					te.selAnchor = te.cursorPos
				}
			} else {
				te.selAnchor = -1
			}
		}

		lines := te.buildLineInfos(font, wrapWidth)
		curLineIdx, curCol := locateCursorLine(lines, te.cursorPos)
		te.manualScroll = false

		switch ke.Key {
		case sdl.K_LEFT:
			te.hasPrefX = false
			if !shift && te.hasSelection() {
				s, _ := te.selectionRange()
				te.cursorPos = s
				te.selAnchor = -1
			} else if te.cursorPos > 0 {
				updateAnchor()
				te.cursorPos--
			}
			return true

		case sdl.K_RIGHT:
			te.hasPrefX = false
			if !shift && te.hasSelection() {
				_, end := te.selectionRange()
				te.cursorPos = end
				te.selAnchor = -1
			} else if te.cursorPos < len(te.runes) {
				updateAnchor()
				te.cursorPos++
			}
			return true

		case sdl.K_UP:
			updateAnchor()
			if curLineIdx > 0 {
				if !te.hasPrefX && font != nil {
					lineRunes := []rune(lines[curLineIdx].text)
					te.preferredX, _ = MeasureText(font, string(lineRunes[:curCol]))
					te.hasPrefX = true
				}
				prevLine := lines[curLineIdx-1]
				te.cursorPos = prevLine.startIdx + te.findColInLine(font, prevLine.text, te.preferredX)
			} else {
				te.cursorPos = 0
			}
			return true

		case sdl.K_DOWN:
			updateAnchor()
			if curLineIdx < len(lines)-1 {
				if !te.hasPrefX && font != nil {
					lineRunes := []rune(lines[curLineIdx].text)
					te.preferredX, _ = MeasureText(font, string(lineRunes[:curCol]))
					te.hasPrefX = true
				}
				nextLine := lines[curLineIdx+1]
				te.cursorPos = nextLine.startIdx + te.findColInLine(font, nextLine.text, te.preferredX)
			} else {
				te.cursorPos = len(te.runes)
			}
			return true

		case sdl.K_HOME:
			te.hasPrefX = false
			updateAnchor()
			te.cursorPos = lines[curLineIdx].startIdx
			return true

		case sdl.K_END:
			te.hasPrefX = false
			updateAnchor()
			te.cursorPos = lines[curLineIdx].endIdx
			return true

		case sdl.K_RETURN, sdl.K_KP_ENTER:
			if !te.ReadOnly {
				te.insertRunesAtCursor([]rune{'\n'})
			}
			return true

		case sdl.K_TAB:
			if !te.ReadOnly {
				te.insertRunesAtCursor([]rune("    "))
			}
			return true

		case sdl.K_BACKSPACE:
			te.hasPrefX = false
			if !te.ReadOnly {
				if te.hasSelection() {
					te.deleteSelection()
					te.TextChanged.Emit(te.ToPlainText())
				} else if te.cursorPos > 0 {
					te.runes = append(te.runes[:te.cursorPos-1], te.runes[te.cursorPos:]...)
					te.cursorPos--
					te.TextChanged.Emit(te.ToPlainText())
				}
			}
			return true

		case sdl.K_DELETE:
			te.hasPrefX = false
			if !te.ReadOnly {
				if te.hasSelection() {
					te.deleteSelection()
					te.TextChanged.Emit(te.ToPlainText())
				} else if te.cursorPos < len(te.runes) {
					te.runes = append(te.runes[:te.cursorPos], te.runes[te.cursorPos+1:]...)
					te.TextChanged.Emit(te.ToPlainText())
				}
			}
			return true
		}
	}

	return false
}

func (te *QTextEdit) findColInLine(font *ttf.Font, lineText string, targetRelX float32) int {
	lineRunes := []rune(lineText)
	if font == nil || targetRelX <= 0 || len(lineRunes) == 0 {
		return 0
	}
	bestCol := 0
	minDiff := math.Abs(float64(targetRelX))
	for i := 1; i <= len(lineRunes); i++ {
		w, _ := MeasureText(font, string(lineRunes[:i]))
		diff := math.Abs(float64(targetRelX - w))
		if diff < minDiff {
			minDiff = diff
			bestCol = i
		}
	}
	return bestCol
}

func (te *QTextEdit) findClosestCursorPos2D(font *ttf.Font, bounds QRect, padX, padY, wrapWidth, clickX, clickY float32) int {
	lines := te.buildLineInfos(font, wrapWidth)
	if font == nil || len(lines) == 0 {
		return 0
	}
	lineH := float32(font.Height()) + 4.0
	relY := (clickY - (bounds.Y + padY)) + te.scrollY
	lineIdx := int(relY / lineH)
	if lineIdx < 0 {
		lineIdx = 0
	}
	if lineIdx >= len(lines) {
		lineIdx = len(lines) - 1
	}
	relX := (clickX - (bounds.X + padX)) + te.scrollX
	col := te.findColInLine(font, lines[lineIdx].text, relX)
	return lines[lineIdx].startIdx + col
}

func (te *QTextEdit) Draw(renderer *sdl.Renderer) {
	bounds := te.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}
	// 1. 背景色
	background := palette.disabledSurface
	if te.Enabled {
		background = palette.surface
	}
	if te.hasBackgroundColor {
		background = te.backgroundColor
	}
	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(rect)
	// 2. 枠線（フォーカス時は Qt ブルー）
	if te.focused && te.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(rect)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if te.hovered && te.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(rect)
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(rect)
	}
	font := te.ResolveFont()
	if font == nil {
		return
	}

	const padX float32 = 10.0
	const padY float32 = 8.0
	const scrollBarW float32 = 8.0

	innerW := bounds.W - (padX * 2) - scrollBarW
	innerH := bounds.H - (padY * 2)

	if innerW <= 0 || innerH <= 0 {
		return
	}
	fontH := float32(font.Height())
	lineStep := fontH + 4.0
	lines := te.buildLineInfos(font, te.lineWrapAvailableWidth(font, innerW))
	curLineIdx, curCol := locateCursorLine(lines, te.cursorPos)

	// 3. カーソル位置に基づく縦・横スクロール追従
	// 3. カーソル位置に基づく縦・横スクロール追従
	curLineRunes := []rune(lines[curLineIdx].text)
	beforeWidth, _ := MeasureText(font, string(curLineRunes[:curCol]))
	editingWidth, _ := MeasureText(font, te.editingText)
	caretXRel := beforeWidth + editingWidth
	caretYRel := float32(curLineIdx) * lineStep

	if !te.manualScroll {
		if caretXRel-te.scrollX > innerW {
			te.scrollX = caretXRel - innerW
		} else if beforeWidth-te.scrollX < 0 {
			te.scrollX = beforeWidth
		}
		if len(te.runes) == 0 && te.editingText == "" {
			te.scrollX = 0
		}

		if caretYRel+lineStep-te.scrollY > innerH {
			te.scrollY = caretYRel + lineStep - innerH
		} else if caretYRel-te.scrollY < 0 {
			te.scrollY = caretYRel
		}
	}

	totalContentH := float32(len(lines)) * lineStep
	maxScrollY := totalContentH - innerH
	if maxScrollY < 0 {
		maxScrollY = 0
	}
	if te.scrollY > maxScrollY {
		te.scrollY = maxScrollY
	}
	if te.scrollY < 0 {
		te.scrollY = 0
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + padX - 2),
		Y: int32(bounds.Y + padY - 2),
		W: int32(innerW + 4),
		H: int32(innerH + 4),
	})

	baseX := bounds.X + padX - te.scrollX
	baseY := bounds.Y + padY - te.scrollY
	// プレースホルダー表示
	if len(te.runes) == 0 && te.editingText == "" && !te.focused {
		RenderText(renderer, font, te.PlaceholderText, baseX, baseY, palette.placeholder)
		restoreClip(renderer, prevClip)
		return
	}
	textColor := palette.text
	if !te.Enabled {
		textColor = palette.disabledText
	}
	if te.hasTextColor {
		textColor = te.textColor
	}
	hasSel := te.focused && te.hasSelection()
	selS, selE := te.selectionRange()

	var imeAreaX, imeAreaY float32
	var cursorOffsetPx int32
	// 4. 各行の描画
	for idx, line := range lines {
		lineY := baseY + float32(idx)*lineStep

		// 画面外の行は描画をスキップして高速化
		if lineY+lineStep < bounds.Y || lineY > bounds.Y+bounds.H {
			continue
		}

		// 選択範囲がある行の描画（選択部分だけ青背景＋反転文字色）
		if hasSel && selE > line.startIdx && selS <= line.endIdx && te.editingText == "" {
			lineRunes := []rune(line.text)
			sCol := clampInt(selS-line.startIdx, 0, len(lineRunes))
			eCol := clampInt(selE-line.startIdx, 0, len(lineRunes))

			preStr := string(lineRunes[:sCol])
			selStr := string(lineRunes[sCol:eCol])
			postStr := string(lineRunes[eCol:])

			preW, _ := MeasureText(font, preStr)
			selW, _ := MeasureText(font, selStr)
			bgW := selW
			if selE > line.endIdx {
				bgW += 8.0 // 改行自体も選択されている場合は行末に幅を足す
			}

			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
			renderer.RenderFillRect(&sdl.FRect{
				X: baseX + preW,
				Y: lineY,
				W: bgW,
				H: fontH,
			})

			RenderText(renderer, font, preStr, baseX, lineY, textColor)
			RenderText(renderer, font, selStr, baseX+preW, lineY, selectionTextColor())
			RenderText(renderer, font, postStr, baseX+preW+selW, lineY, textColor)

			// この行にカーソルがある場合は点滅カーソルも重ねて描画
			if idx == curLineIdx && te.focused && !te.ReadOnly && (sdl.Ticks()/500)%2 == 0 {
				caretX := baseX + beforeWidth
				renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, 255)
				renderer.RenderLine(caretX, lineY+2, caretX, lineY+fontH-2)
			}
			continue
		}

		if idx != curLineIdx {
			// カーソルがない通常行はそのまま1行描画
			RenderText(renderer, font, line.text, baseX, lineY, textColor)
			continue
		}

		// カーソルがある行：前・変換中（またはカーソル）・後の3分割描画
		lineRunes := []rune(line.text)
		beforeStr := string(lineRunes[:curCol])
		afterStr := string(lineRunes[curCol:])
		RenderText(renderer, font, beforeStr, baseX, lineY, textColor)

		currentX := baseX + beforeWidth
		imeAreaX = currentX
		imeAreaY = lineY
		if te.focused && te.editingText != "" {
			RenderText(renderer, font, te.editingText, currentX, lineY, palette.imeText)
			uY := lineY + fontH - 2
			accent := palette.accent
			accent.A = 160
			renderer.SetDrawColor(accent.R, accent.G, accent.B, accent.A)
			renderer.RenderLine(currentX, uY, currentX+editingWidth, uY)

			editRunes := []rune(te.editingText)
			sIdx := clampInt(int(te.editingStart), 0, len(editRunes))
			eIdx := clampInt(int(te.editingStart+te.editingLength), sIdx, len(editRunes))
			preW, _ := MeasureText(font, string(editRunes[:sIdx]))
			selW, _ := MeasureText(font, string(editRunes[sIdx:eIdx]))

			cursorOffsetPx = int32(preW)
			if selW > 0 {
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
				renderer.RenderLine(currentX+preW, uY-1, currentX+preW+selW, uY-1)
				renderer.RenderLine(currentX+preW, uY, currentX+preW+selW, uY)
			}
			currentX += editingWidth
		} else if te.focused && !te.ReadOnly {
			if (sdl.Ticks()/500)%2 == 0 {
				renderer.SetDrawColor(textColor.R, textColor.G, textColor.B, textColor.A)
				renderer.RenderLine(currentX, lineY+2, currentX, lineY+fontH-2)
			}
		}
		RenderText(renderer, font, afterStr, currentX, lineY, textColor)
	}
	restoreClip(renderer, prevClip)

	// 5. 縦スクロールバーの描画（コンテンツが枠を超えた場合）
	if totalContentH > innerH {
		sbX := bounds.X + bounds.W - scrollBarW - 2
		sbTrackY := bounds.Y + 4
		sbTrackH := bounds.H - 8
		thumbH := sbTrackH * (innerH / totalContentH)
		if thumbH < 20 {
			thumbH = 20
		}
		thumbY := sbTrackY + (sbTrackH-thumbH)*(te.scrollY/maxScrollY)
		renderer.SetDrawColor(palette.scrollbar.R, palette.scrollbar.G, palette.scrollbar.B, palette.scrollbar.A)
		renderer.RenderFillRect(&sdl.FRect{
			X: sbX,
			Y: thumbY,
			W: scrollBarW - 2,
			H: thumbH,
		})
	}

	// 6. OSのIME変換候補ウィンドウ位置の同期
	if te.focused && te.Enabled && !te.ReadOnly {
		imeX := math.Max(float64(bounds.X+padX), float64(imeAreaX))
		area := &sdl.Rect{
			X: int32(imeX),
			Y: int32(imeAreaY),
			W: 400,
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

func (te *QTextEdit) calcScrollBarMetrics(font *ttf.Font, bounds QRect) scrollBarMetrics {
	const padY float32 = 8.0
	const scrollBarW float32 = 10.0

	innerH := bounds.H - (padY * 2)
	if font == nil || innerH <= 0 {
		return scrollBarMetrics{visible: false}
	}

	lineStep := float32(font.Height()) + 4.0
	const padX float32 = 10.0
	wrapWidth := te.lineWrapAvailableWidth(font, bounds.W-padX*2-8)
	lines := te.buildLineInfos(font, wrapWidth)
	totalContentH := float32(len(lines)) * lineStep

	if totalContentH <= innerH {
		return scrollBarMetrics{visible: false}
	}

	maxScrollY := totalContentH - innerH
	trackRect := QRect{
		X: bounds.X + bounds.W - scrollBarW - 2,
		Y: bounds.Y + 4,
		W: scrollBarW,
		H: bounds.H - 8,
	}

	thumbH := trackRect.H * (innerH / totalContentH)
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > trackRect.H {
		thumbH = trackRect.H
	}

	ratio := float32(0)
	if maxScrollY > 0 {
		ratio = te.scrollY / maxScrollY
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
	}

	thumbY := trackRect.Y + (trackRect.H-thumbH)*ratio
	thumbRect := QRect{
		X: trackRect.X,
		Y: thumbY,
		W: trackRect.W,
		H: thumbH,
	}

	return scrollBarMetrics{
		visible:    true,
		trackRect:  trackRect,
		thumbRect:  thumbRect,
		maxScrollY: maxScrollY,
	}
}
