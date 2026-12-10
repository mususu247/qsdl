package qsdl

import (
	"fmt"
	"math"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type QPlainTextLineWrapMode int

const (
	QPlainTextWidgetWidth QPlainTextLineWrapMode = iota
	QPlainTextNoWrap
)

type plainUndoState struct {
	text   string
	cursor int
}

type plainVisualLine struct {
	text       string
	blockIndex int
	isFirstSeg bool
	startIdx   int
	endIdx     int
	canFold    bool
	isFolded   bool
}

type QPlainTextEdit struct {
	QBaseWidget
	PlaceholderText   string
	Enabled           bool
	ReadOnly          bool
	LineWrapMode      QPlainTextLineWrapMode
	LineNumbers       bool
	HighlightCurrLine bool
	MaximumBlockCount int
	TabStopSpaces     int
	CodeFolding       bool
	foldedBlocks      map[int]bool

	focused       bool
	hovered       bool
	runes         []rune
	cursorPos     int
	selAnchor     int
	draggingText  bool
	editingText   string
	editingStart  int32
	editingLength int32

	scrollX           float32
	scrollY           float32
	draggingVScroll   bool
	vScrollDragStartY float32
	vScrollStartVal   float32
	vScrollHovered    bool

	draggingHScroll   bool
	hScrollDragStartX float32
	hScrollStartVal   float32
	hScrollHovered    bool

	undoStack []plainUndoState
	redoStack []plainUndoState

	inputWindowID  sdl.WindowID
	hasInputWindow bool

	TextChanged           QSignal[struct{}]
	CursorPositionChanged QSignal[struct{}]
}

// 79 Line.
func NewQPlainTextEdit(placeholder string) *QPlainTextEdit {
	return &QPlainTextEdit{
		PlaceholderText:   placeholder,
		Enabled:           true,
		LineWrapMode:      QPlainTextWidgetWidth,
		LineNumbers:       true,
		HighlightCurrLine: true,
		TabStopSpaces:     4,
		selAnchor:         -1,
	}
}

// 92 Line.
func (pe *QPlainTextEdit) ToPlainText() string {
	return string(pe.runes)
}

// 97 Line.
func (pe *QPlainTextEdit) SetLineWrapMode(mode QPlainTextLineWrapMode) {
	pe.LineWrapMode = mode
	if mode == QPlainTextWidgetWidth {
		pe.scrollX = 0
	}
}

// 105 Line.
func (pe *QPlainTextEdit) SetLineNumbersVisible(visible bool) {
	pe.LineNumbers = visible
}

// 110 Line.
func (pe *QPlainTextEdit) SetMaximumBlockCount(count int) {
	pe.MaximumBlockCount = max(count, 0)
	pe.trimBlocksIfNeeded()
}

// 116 Line.
func (pe *QPlainTextEdit) SetPlainText(text string) {
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	pe.runes = []rune(norm)
	pe.trimBlocksIfNeeded()
	pe.cursorPos = len(pe.runes)
	pe.selAnchor = -1
	pe.editingText = ""
	pe.scrollX = 0
	pe.scrollY = 0
	pe.undoStack = nil
	pe.redoStack = nil
	pe.TextChanged.Emit(struct{}{})
	pe.CursorPositionChanged.Emit(struct{}{})
}

// 133 Line.
func (pe *QPlainTextEdit) AppendPlainText(text string) {
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	if len(pe.runes) > 0 {
		pe.runes = append(pe.runes, '\n')
	}
	pe.runes = append(pe.runes, []rune(norm)...)
	pe.trimBlocksIfNeeded()
	pe.cursorPos = len(pe.runes)
	pe.selAnchor = -1
	pe.TextChanged.Emit(struct{}{})
}

// 147 Line.
func (pe *QPlainTextEdit) Clear() {
	if len(pe.runes) == 0 {
		return
	}
	pe.pushUndo()
	pe.runes = nil
	pe.cursorPos = 0
	pe.selAnchor = -1
	pe.scrollX = 0
	pe.scrollY = 0
	pe.TextChanged.Emit(struct{}{})
}

// 161 Line.
func (pe *QPlainTextEdit) trimBlocksIfNeeded() {
	if pe.MaximumBlockCount <= 0 {
		return
	}
	lines := strings.Split(string(pe.runes), "\n")
	if len(lines) > pe.MaximumBlockCount {
		trimmed := strings.Join(lines[len(lines)-pe.MaximumBlockCount:], "\n")
		pe.runes = []rune(trimmed)
		pe.cursorPos = min(pe.cursorPos, len(pe.runes))
	}
}

// 174 Line.
func (pe *QPlainTextEdit) pushUndo() {
	const maxHistory = 64
	state := plainUndoState{text: string(pe.runes), cursor: pe.cursorPos}
	if len(pe.undoStack) > 0 && pe.undoStack[len(pe.undoStack)-1].text == state.text {
		return
	}
	pe.undoStack = append(pe.undoStack, state)
	if len(pe.undoStack) > maxHistory {
		pe.undoStack = pe.undoStack[1:]
	}
	pe.redoStack = nil
}

// 188 Line.
func (pe *QPlainTextEdit) Undo() {
	if pe.ReadOnly || len(pe.undoStack) == 0 {
		return
	}
	pe.redoStack = append(pe.redoStack, plainUndoState{text: string(pe.runes), cursor: pe.cursorPos})
	last := pe.undoStack[len(pe.undoStack)-1]
	pe.undoStack = pe.undoStack[:len(pe.undoStack)-1]
	pe.runes = []rune(last.text)
	pe.cursorPos = clampInt(last.cursor, 0, len(pe.runes))
	pe.selAnchor = -1
	pe.TextChanged.Emit(struct{}{})
}

// 202  Line.
func (pe *QPlainTextEdit) Redo() {
	if pe.ReadOnly || len(pe.redoStack) == 0 {
		return
	}
	pe.undoStack = append(pe.undoStack, plainUndoState{text: string(pe.runes), cursor: pe.cursorPos})
	next := pe.redoStack[len(pe.redoStack)-1]
	pe.redoStack = pe.redoStack[:len(pe.redoStack)-1]
	pe.runes = []rune(next.text)
	pe.cursorPos = clampInt(next.cursor, 0, len(pe.runes))
	pe.selAnchor = -1
	pe.TextChanged.Emit(struct{}{})
}

// 216 Line.
func (pe *QPlainTextEdit) SetReadOnly(ro bool) {
	pe.ReadOnly = ro
	if ro {
		pe.editingText = ""
	}
}

// 224 Line.
func (pe *QPlainTextEdit) clearFocusOnly() {
	pe.focused = false
	pe.hasInputWindow = false
	pe.editingText = ""
	pe.selAnchor = -1
}

// 232 Line.
func (pe *QPlainTextEdit) SetFocus(focused bool, winID sdl.WindowID) {
	if pe.focused == focused {
		if focused {
			pe.inputWindowID = winID
			pe.hasInputWindow = true
		}
		return
	}
	wasFocused := pe.focused
	pe.focused = focused
	pe.inputWindowID = winID
	pe.hasInputWindow = focused

	if app := QApp(); app != nil {
		if focused {
			app.setFocusedInput(pe)
		} else if app.focusedInput == pe {
			app.focusedInput = nil
		}
		if win := app.WindowByID(winID); win != nil {
			if focused && pe.Enabled && !pe.ReadOnly {
				b := pe.GetBounds()
				win.StartTextInput(&sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)})
			} else if wasFocused && app.focusedInput == nil {
				pe.editingText = ""
				pe.selAnchor = -1
				win.StopTextInput()
			}
		}
	}
}

// 265 Line.
func (pe *QPlainTextEdit) hasSelection() bool {
	return pe.selAnchor >= 0 && pe.selAnchor != pe.cursorPos
}

// 270 Line.
func (pe *QPlainTextEdit) selectionRange() (int, int) {
	if !pe.hasSelection() {
		return pe.cursorPos, pe.cursorPos
	}
	if pe.selAnchor < pe.cursorPos {
		return pe.selAnchor, pe.cursorPos
	}
	return pe.cursorPos, pe.selAnchor
}

// 281 Line.
func (pe *QPlainTextEdit) deleteSelection() {
	if !pe.hasSelection() {
		return
	}
	s, end := pe.selectionRange()
	pe.runes = append(pe.runes[:s], pe.runes[end:]...)
	pe.cursorPos = s
	pe.selAnchor = -1
}

// 292 Line.
func (pe *QPlainTextEdit) insertRunes(ins []rune) {
	if len(ins) == 0 {
		return
	}
	pe.pushUndo()
	if pe.hasSelection() {
		pe.deleteSelection()
	}
	next := make([]rune, 0, len(pe.runes)+len(ins))
	next = append(next, pe.runes[:pe.cursorPos]...)
	next = append(next, ins...)
	next = append(next, pe.runes[pe.cursorPos:]...)
	pe.runes = next
	pe.cursorPos += len(ins)
	pe.trimBlocksIfNeeded()
	pe.TextChanged.Emit(struct{}{})
	pe.CursorPositionChanged.Emit(struct{}{})
}

// 312 Line.
func (pe *QPlainTextEdit) gutterWidth(font *ttf.Font) float32 {
	if !pe.LineNumbers && !pe.CodeFolding {
		return 0
	}
	blockCount := 1
	for _, r := range pe.runes {
		if r == '\n' {
			blockCount++
		}
	}
	digits := len(fmt.Sprintf("%d", max(blockCount, 99)))
	charW := float32(8)
	if font != nil {
		charW, _ = MeasureText(font, "0")
	}
	w := float32(12)
	if pe.LineNumbers {
		w += charW*float32(digits) + 8
	}
	if pe.CodeFolding {
		w += 16
	}
	return max(w, 36)
}

// 338 Line.
func (pe *QPlainTextEdit) buildVisualLines(font *ttf.Font, wrapW float32) ([]plainVisualLine, float32) {
	var lines []plainVisualLine
	var maxLineW float32
	n := len(pe.runes)
	blockIdx := 0
	segStart := 0
	isFirst := true
	curW := float32(0)

	foldRanges := pe.computeFoldRanges()
	hideUntilBlock := -1

	for i := 0; i <= n; i++ {
		if i == n || pe.runes[i] == '\n' {
			if blockIdx <= hideUntilBlock {
				segStart = i + 1
				blockIdx++
				isFirst = true
				curW = 0
				continue
			}

			endFold, canFold := foldRanges[blockIdx]
			isFolded := canFold && pe.foldedBlocks[blockIdx]
			if isFolded && endFold > hideUntilBlock {
				hideUntilBlock = endFold
			}

			segText := string(pe.runes[segStart:i])
			if font != nil {
				w, _ := MeasureText(font, segText)
				if isFolded {
					w += 42
				}
				if w > maxLineW {
					maxLineW = w
				}
			}
			lines = append(lines, plainVisualLine{
				text:       segText,
				blockIndex: blockIdx,
				isFirstSeg: isFirst,
				startIdx:   segStart,
				endIdx:     i,
				canFold:    canFold && isFirst,
				isFolded:   isFolded && isFirst,
			})
			segStart = i + 1
			blockIdx++
			isFirst = true
			curW = 0
			continue
		}

		if blockIdx <= hideUntilBlock {
			continue
		}

		if pe.LineWrapMode == QPlainTextWidgetWidth && font != nil && wrapW > 20 {
			chW, _ := MeasureText(font, string(pe.runes[i]))
			if curW+chW > wrapW && i > segStart {
				segText := string(pe.runes[segStart:i])
				lines = append(lines, plainVisualLine{
					text:       segText,
					blockIndex: blockIdx,
					isFirstSeg: isFirst,
					startIdx:   segStart,
					endIdx:     i,
				})
				segStart = i
				isFirst = false
				curW = chW
				continue
			}
			curW += chW
		}
	}
	if len(lines) == 0 {
		lines = append(lines, plainVisualLine{isFirstSeg: true})
	}
	return lines, maxLineW
}

// 422 Line.
func (pe *QPlainTextEdit) scrollMetrics(font *ttf.Font) (
	vVis bool, vTrack, vThumb QRect, maxY float32,
	hVis bool, hTrack, hThumb QRect, maxX float32,
	textArea QRect, lines []plainVisualLine, lineH float32,
) {
	bounds := pe.GetBounds()
	gw := pe.gutterWidth(font)
	const sbSize float32 = 10
	const padX float32 = 8
	const padY float32 = 6

	lineH = float32(20)
	if font != nil {
		lineH = float32(font.Height()) + 4
	}

	rawW := max(bounds.W-gw-2, 0)
	rawH := max(bounds.H-2, 0)

	lines, maxContentW := pe.buildVisualLines(font, max(rawW-padX*2-sbSize, 0))
	totalH := float32(len(lines))*lineH + padY*2
	totalW := maxContentW + padX*2

	vVis = totalH > rawH && rawH > sbSize
	hVis = pe.LineWrapMode == QPlainTextNoWrap && totalW > rawW && rawW > sbSize

	viewW := rawW
	if vVis {
		viewW = max(viewW-sbSize, 0)
	}
	viewH := rawH
	if hVis {
		viewH = max(viewH-sbSize, 0)
	}

	if pe.LineWrapMode == QPlainTextWidgetWidth {
		lines, _ = pe.buildVisualLines(font, max(viewW-padX*2, 0))
		totalH = float32(len(lines))*lineH + padY*2
		vVis = totalH > viewH && viewH > sbSize
	}

	textArea = QRect{X: bounds.X + 1 + gw, Y: bounds.Y + 1, W: viewW, H: viewH}

	if vVis && viewH > 0 {
		maxY = max(totalH-viewH, 0)
		vTrack = QRect{X: bounds.X + bounds.W - sbSize - 1, Y: bounds.Y + 1, W: sbSize, H: viewH}
		thumbH := clampFloat32(vTrack.H*(viewH/totalH), 24, vTrack.H)
		ratio := float32(0)
		if maxY > 0 {
			ratio = clampFloat32(pe.scrollY/maxY, 0, 1)
		}
		vThumb = QRect{X: vTrack.X, Y: vTrack.Y + (vTrack.H-thumbH)*ratio, W: vTrack.W, H: thumbH}
	}

	if hVis && viewW > 0 {
		maxX = max(totalW-viewW, 0)
		hTrack = QRect{X: textArea.X, Y: bounds.Y + bounds.H - sbSize - 1, W: viewW, H: sbSize}
		thumbW := clampFloat32(hTrack.W*(viewW/totalW), 24, hTrack.W)
		ratio := float32(0)
		if maxX > 0 {
			ratio = clampFloat32(pe.scrollX/maxX, 0, 1)
		}
		hThumb = QRect{X: hTrack.X + (hTrack.W-thumbW)*ratio, Y: hTrack.Y, W: thumbW, H: hTrack.H}
	}
	return
}

// 490 Line.
func (pe *QPlainTextEdit) cursorFromScreenPos(font *ttf.Font, textArea QRect, lines []plainVisualLine, lineH, px, py float32) int {
	if len(lines) == 0 {
		return 0
	}
	const padX float32 = 8
	const padY float32 = 6
	rowIdx := clampInt(int(((py-textArea.Y-padY)+pe.scrollY)/lineH), 0, len(lines)-1)
	ln := lines[rowIdx]
	if font == nil || ln.startIdx >= ln.endIdx {
		return ln.startIdx
	}

	baseX := textArea.X + padX - pe.scrollX
	bestPos := ln.startIdx
	minDiff := math.Abs(float64(px - baseX))
	lineRunes := pe.runes[ln.startIdx:ln.endIdx]
	for i := 1; i <= len(lineRunes); i++ {
		w, _ := MeasureText(font, string(lineRunes[:i]))
		diff := math.Abs(float64(px - (baseX + w)))
		if diff < minDiff {
			minDiff = diff
			bestPos = ln.startIdx + i
		}
	}
	return bestPos
}

// 518 Line.
func (pe *QPlainTextEdit) ensureCursorVisible(font *ttf.Font) {
	_, _, _, maxY, _, _, _, maxX, textArea, lines, lineH := pe.scrollMetrics(font)
	const padX float32 = 8
	const padY float32 = 6

	curRow := 0
	for i, ln := range lines {
		if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
			curRow = i
			break
		}
	}
	topY := float32(curRow) * lineH
	botY := topY + lineH
	viewH := max(textArea.H-padY*2, 0)
	if topY < pe.scrollY {
		pe.scrollY = topY
	} else if botY > pe.scrollY+viewH {
		pe.scrollY = botY - viewH
	}
	pe.scrollY = clampFloat32(pe.scrollY, 0, maxY)

	if pe.LineWrapMode == QPlainTextNoWrap && font != nil {
		ln := lines[curRow]
		colIdx := clampInt(pe.cursorPos-ln.startIdx, 0, len([]rune(ln.text)))
		preW, _ := MeasureText(font, string([]rune(ln.text)[:colIdx]))
		viewW := max(textArea.W-padX*2, 0)
		if preW < pe.scrollX {
			pe.scrollX = preW
		} else if preW > pe.scrollX+viewW {
			pe.scrollX = preW - viewW
		}
		pe.scrollX = clampFloat32(pe.scrollX, 0, maxX)
	}
}

// 555 Line.
func (pe *QPlainTextEdit) HandleEvent(event *sdl.Event) bool {
	if !pe.Enabled {
		return false
	}
	bounds := pe.GetBounds()
	font := pe.ResolveFont()
	vVis, vTrack, vThumb, vMaxY, hVis, hTrack, hThumb, hMaxX, textArea, lines, lineH := pe.scrollMetrics(font)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		pe.hovered = bounds.Contains(me.X, me.Y)
		pe.vScrollHovered = vVis && vTrack.Contains(me.X, me.Y)
		pe.hScrollHovered = hVis && hTrack.Contains(me.X, me.Y)

		if pe.draggingVScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - pe.vScrollDragStartY
				pe.scrollY = clampFloat32(pe.vScrollStartVal+(delta/movable)*vMaxY, 0, vMaxY)
			}
			return true
		}
		if pe.draggingHScroll && hVis {
			if movable := hTrack.W - hThumb.W; movable > 0 {
				delta := me.X - pe.hScrollDragStartX
				pe.scrollX = clampFloat32(pe.hScrollStartVal+(delta/movable)*hMaxX, 0, hMaxX)
			}
			return true
		}
		if pe.draggingText && pe.focused && pe.editingText == "" {
			pe.cursorPos = pe.cursorFromScreenPos(font, textArea, lines, lineH, me.X, me.Y)
			return true
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if vVis && vTrack.Contains(be.X, be.Y) {
			pe.SetFocus(true, be.WindowID)
			if vThumb.Contains(be.X, be.Y) {
				pe.draggingVScroll = true
				pe.vScrollDragStartY = be.Y
				pe.vScrollStartVal = pe.scrollY
			} else if movable := vTrack.H - vThumb.H; movable > 0 {
				ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
				pe.scrollY = ratio * vMaxY
				pe.draggingVScroll = true
				pe.vScrollDragStartY = be.Y
				pe.vScrollStartVal = pe.scrollY
			}
			return true
		}
		if hVis && hTrack.Contains(be.X, be.Y) {
			pe.SetFocus(true, be.WindowID)
			if hThumb.Contains(be.X, be.Y) {
				pe.draggingHScroll = true
				pe.hScrollDragStartX = be.X
				pe.hScrollStartVal = pe.scrollX
			} else if movable := hTrack.W - hThumb.W; movable > 0 {
				ratio := clampFloat32((be.X-hThumb.W/2-hTrack.X)/movable, 0, 1)
				pe.scrollX = ratio * hMaxX
				pe.draggingHScroll = true
				pe.hScrollDragStartX = be.X
				pe.hScrollStartVal = pe.scrollX
			}
			return true
		}
		if bounds.Contains(be.X, be.Y) {
			pe.SetFocus(true, be.WindowID)
			gw := pe.gutterWidth(font)
			if pe.CodeFolding && gw > 0 && be.X >= bounds.X+1 && be.X <= bounds.X+1+gw {
				const padY float32 = 6
				rowIdx := int(((be.Y - textArea.Y - padY) + pe.scrollY) / lineH)
				if rowIdx >= 0 && rowIdx < len(lines) && lines[rowIdx].canFold {
					pe.ToggleFoldBlock(lines[rowIdx].blockIndex)
					return true
				}
			}
			if pe.editingText == "" {
				pos := pe.cursorFromScreenPos(font, textArea, lines, lineH, be.X, be.Y)
				pe.cursorPos = pos
				pe.selAnchor = pos
				pe.draggingText = true
				pe.CursorPositionChanged.Emit(struct{}{})
			}
			return true
		}
		pe.SetFocus(false, be.WindowID)
		return false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			if pe.draggingVScroll || pe.draggingHScroll {
				pe.draggingVScroll = false
				pe.draggingHScroll = false
				return true
			}
			if pe.draggingText {
				pe.draggingText = false
				if pe.selAnchor == pe.cursorPos {
					pe.selAnchor = -1
				}
				return true
			}
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || pe.focused {
			if (sdl.GetModState() & sdl.KMOD_SHIFT) != 0 {
				pe.scrollX = clampFloat32(pe.scrollX-we.Y*40, 0, hMaxX)
			} else {
				pe.scrollY = clampFloat32(pe.scrollY-we.Y*lineH*2, 0, vMaxY)
				pe.scrollX = clampFloat32(pe.scrollX+we.X*40, 0, hMaxX)
			}
			return true
		}
	}

	if !pe.focused {
		return false
	}

	switch event.Type {
	case sdl.EVENT_TEXT_EDITING:
		if pe.ReadOnly {
			return false
		}
		ee := event.TextEditingEvent()
		if pe.hasSelection() && ee.Text != "" {
			pe.pushUndo()
			pe.deleteSelection()
			pe.TextChanged.Emit(struct{}{})
		}
		pe.editingText = ee.Text
		pe.editingStart = ee.Start
		pe.editingLength = ee.Length
		return true

	case sdl.EVENT_TEXT_INPUT:
		if pe.ReadOnly {
			return false
		}
		te := event.TextInputEvent()
		pe.editingText = ""
		pe.insertRunes([]rune(te.Text))
		pe.ensureCursorVisible(font)
		return true

	case sdl.EVENT_KEY_DOWN:
		if pe.editingText != "" {
			return true
		}
		ke := event.KeyboardEvent()
		ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
		shift := (ke.Mod & sdl.KMOD_SHIFT) != 0

		if ctrl {
			switch ke.Key {
			case sdl.K_A:
				if len(pe.runes) > 0 {
					pe.selAnchor = 0
					pe.cursorPos = len(pe.runes)
				}
			case sdl.K_C:
				if pe.hasSelection() {
					s, end := pe.selectionRange()
					sdl.SetClipboardText(string(pe.runes[s:end]))
				}
			case sdl.K_X:
				if !pe.ReadOnly && pe.hasSelection() {
					pe.pushUndo()
					s, end := pe.selectionRange()
					sdl.SetClipboardText(string(pe.runes[s:end]))
					pe.deleteSelection()
					pe.TextChanged.Emit(struct{}{})
				}
			case sdl.K_V:
				if !pe.ReadOnly {
					if clip, err := sdl.GetClipboardText(); err == nil && clip != "" {
						norm := strings.ReplaceAll(clip, "\r\n", "\n")
						norm = strings.ReplaceAll(norm, "\r", "\n")
						pe.insertRunes([]rune(norm))
						pe.ensureCursorVisible(font)
					}
				}
			case sdl.K_Z:
				if shift {
					pe.Redo()
				} else {
					pe.Undo()
				}
			case sdl.K_Y:
				pe.Redo()
			case sdl.K_LEFTBRACKET:
				if shift && pe.CodeFolding {
					for _, ln := range lines {
						if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx && ln.canFold {
							pe.FoldBlock(ln.blockIndex)
							break
						}
					}
				}
			case sdl.K_RIGHTBRACKET:
				if shift && pe.CodeFolding {
					for _, ln := range lines {
						if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx && ln.canFold {
							pe.UnfoldBlock(ln.blockIndex)
							break
						}
					}
				}
			}
			return true
		}
		updateAnchor := func() {
			if shift {
				if pe.selAnchor < 0 {
					pe.selAnchor = pe.cursorPos
				}
			} else {
				pe.selAnchor = -1
			}
		}
		switch ke.Key {
		case sdl.K_HOME:
			updateAnchor()
			for _, ln := range lines {
				if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
					pe.cursorPos = ln.startIdx
					break
				}
			}
			pe.ensureCursorVisible(font)
			pe.CursorPositionChanged.Emit(struct{}{})
			return true

		case sdl.K_END:
			updateAnchor()
			for _, ln := range lines {
				if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
					pe.cursorPos = ln.endIdx
					break
				}
			}
			pe.ensureCursorVisible(font)
			pe.CursorPositionChanged.Emit(struct{}{})
			return true

		case sdl.K_LEFT:
			if !shift && pe.hasSelection() {
				s, _ := pe.selectionRange()
				pe.cursorPos = s
				pe.selAnchor = -1
			} else if pe.cursorPos > 0 {
				updateAnchor()
				pe.cursorPos--
			}
			pe.ensureCursorVisible(font)
			return true
		case sdl.K_RIGHT:
			if !shift && pe.hasSelection() {
				_, end := pe.selectionRange()
				pe.cursorPos = end
				pe.selAnchor = -1
			} else if pe.cursorPos < len(pe.runes) {
				updateAnchor()
				pe.cursorPos++
			}
			pe.ensureCursorVisible(font)
			return true
		case sdl.K_UP, sdl.K_DOWN:
			curRow := 0
			for i, ln := range lines {
				if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
					curRow = i
					break
				}
			}
			col := pe.cursorPos - lines[curRow].startIdx
			nextRow := curRow - 1
			if ke.Key == sdl.K_DOWN {
				nextRow = curRow + 1
			}
			if nextRow >= 0 && nextRow < len(lines) {
				updateAnchor()
				target := lines[nextRow]
				pe.cursorPos = min(target.startIdx+col, target.endIdx)
				pe.ensureCursorVisible(font)
			}
			return true
		case sdl.K_TAB:
			if !pe.ReadOnly {
				spaces := strings.Repeat(" ", max(pe.TabStopSpaces, 2))
				pe.insertRunes([]rune(spaces))
				pe.ensureCursorVisible(font)
			}
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER:
			if !pe.ReadOnly {
				pe.insertRunes([]rune{'\n'})
				pe.ensureCursorVisible(font)
			}
			return true
		case sdl.K_BACKSPACE:
			if !pe.ReadOnly {
				if pe.hasSelection() {
					pe.pushUndo()
					pe.deleteSelection()
					pe.TextChanged.Emit(struct{}{})
				} else if pe.cursorPos > 0 {
					pe.pushUndo()
					pe.runes = append(pe.runes[:pe.cursorPos-1], pe.runes[pe.cursorPos:]...)
					pe.cursorPos--
					pe.TextChanged.Emit(struct{}{})
				}
				pe.ensureCursorVisible(font)
			}
			return true
		case sdl.K_DELETE:
			if !pe.ReadOnly {
				if pe.hasSelection() {
					pe.pushUndo()
					pe.deleteSelection()
					pe.TextChanged.Emit(struct{}{})
				} else if pe.cursorPos < len(pe.runes) {
					pe.pushUndo()
					pe.runes = append(pe.runes[:pe.cursorPos], pe.runes[pe.cursorPos+1:]...)
					pe.TextChanged.Emit(struct{}{})
				}
				pe.ensureCursorVisible(font)
			}
			return true
		}
	}
	return false
}

// 897 Line.
func (pe *QPlainTextEdit) Draw(renderer *sdl.Renderer) {
	bounds := pe.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	font := pe.ResolveFont()
	vVis, vTrack, vThumb, maxY, hVis, hTrack, hThumb, maxX, textArea, lines, lineH := pe.scrollMetrics(font)
	pe.scrollY = clampFloat32(pe.scrollY, 0, maxY)
	pe.scrollX = clampFloat32(pe.scrollX, 0, maxX)

	bg := palette.surface
	if !pe.Enabled {
		bg = palette.disabledSurface
	}
	if pe.hasBackgroundColor {
		bg = pe.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	gw := pe.gutterWidth(font)
	if gw > 0 {
		gutterBg := palette.window
		renderer.SetDrawColor(gutterBg.R, gutterBg.G, gutterBg.B, gutterBg.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: gw, H: max(bounds.H-2, 0)})
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(bounds.X+1+gw, bounds.Y+1, bounds.X+1+gw, bounds.Y+bounds.H-2)
	}

	if font != nil && textArea.W > 0 && textArea.H > 0 {
		const padX float32 = 8
		const padY float32 = 6
		fontH := float32(font.Height())
		prevClip, _ := renderer.ClipRect()

		curBlock := 0
		for _, ln := range lines {
			if pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
				curBlock = ln.blockIndex
				break
			}
		}

		if len(pe.runes) == 0 && pe.editingText == "" && !pe.focused && pe.PlaceholderText != "" {
			renderer.SetClipRect(&sdl.Rect{X: int32(textArea.X), Y: int32(textArea.Y), W: int32(textArea.W), H: int32(textArea.H)})
			RenderText(renderer, font, pe.PlaceholderText, textArea.X+padX, textArea.Y+padY, palette.placeholder)
			restoreClip(renderer, prevClip)
		} else {
			hasSel := pe.focused && pe.hasSelection()
			selS, selE := pe.selectionRange()
			textCol := palette.text
			if !pe.Enabled {
				textCol = palette.disabledText
			}
			if pe.hasTextColor {
				textCol = pe.textColor
			}

			curY := textArea.Y + padY - pe.scrollY
			for _, ln := range lines {
				if curY+lineH < textArea.Y {
					curY += lineH
					continue
				}
				if curY > textArea.Y+textArea.H {
					break
				}

				isCurrBlock := pe.focused && pe.HighlightCurrLine && ln.blockIndex == curBlock

				if (pe.LineNumbers || pe.CodeFolding) && gw > 0 && ln.isFirstSeg {
					renderer.SetClipRect(&sdl.Rect{
						X: int32(bounds.X + 1),
						Y: int32(textArea.Y),
						W: int32(gw),
						H: int32(textArea.H),
					})
					foldAreaW := float32(0)
					if pe.CodeFolding {
						foldAreaW = 16
					}
					if pe.LineNumbers {
						numStr := fmt.Sprintf("%d", ln.blockIndex+1)
						nw, _ := MeasureText(font, numStr)
						numCol := palette.placeholder
						if isCurrBlock {
							numCol = palette.accent
						}
						RenderText(renderer, font, numStr, bounds.X+gw-foldAreaW-nw-4, curY+(lineH-fontH)/2, numCol)
					}
					if pe.CodeFolding && ln.canFold {
						cx := bounds.X + 1 + gw - foldAreaW/2
						cy := curY + lineH/2
						iconCol := palette.placeholder
						if ln.isFolded || isCurrBlock {
							iconCol = palette.accent
						}
						renderer.SetDrawColor(iconCol.R, iconCol.G, iconCol.B, iconCol.A)
						if ln.isFolded {
							renderer.RenderLine(cx-2, cy-4, cx+2, cy)
							renderer.RenderLine(cx+2, cy, cx-2, cy+4)
						} else {
							renderer.RenderLine(cx-4, cy-2, cx, cy+2)
							renderer.RenderLine(cx, cy+2, cx+4, cy-2)
						}
					}
				}

				renderer.SetClipRect(&sdl.Rect{
					X: int32(textArea.X),
					Y: int32(textArea.Y),
					W: int32(textArea.W),
					H: int32(textArea.H),
				})

				if isCurrBlock && !hasSel {
					prevMode, _ := renderer.DrawBlendMode()
					renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
					hl := palette.accent
					hl.A = 24
					renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
					renderer.RenderFillRect(&sdl.FRect{X: textArea.X, Y: curY, W: textArea.W, H: lineH})
					renderer.SetDrawBlendMode(prevMode)
				}

				baseX := textArea.X + padX - pe.scrollX
				textY := curY + (lineH-fontH)/2

				if hasSel && selE > ln.startIdx && selS <= ln.endIdx && pe.editingText == "" {
					lineRunes := []rune(ln.text)
					sCol := clampInt(selS-ln.startIdx, 0, len(lineRunes))
					eCol := clampInt(selE-ln.startIdx, 0, len(lineRunes))
					preStr := string(lineRunes[:sCol])
					selStr := string(lineRunes[sCol:eCol])
					postStr := string(lineRunes[eCol:])

					preW, _ := MeasureText(font, preStr)
					selW, _ := MeasureText(font, selStr)
					bgW := selW
					if selE > ln.endIdx {
						bgW += 8
					}
					renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
					renderer.RenderFillRect(&sdl.FRect{X: baseX + preW, Y: textY, W: bgW, H: fontH})

					RenderText(renderer, font, preStr, baseX, textY, textCol)
					RenderText(renderer, font, selStr, baseX+preW, textY, selectionTextColor())
					RenderText(renderer, font, postStr, baseX+preW+selW, textY, textCol)
				} else if pe.focused && pe.cursorPos >= ln.startIdx && pe.cursorPos <= ln.endIdx {
					col := clampInt(pe.cursorPos-ln.startIdx, 0, len([]rune(ln.text)))
					lineRunes := []rune(ln.text)
					before := string(lineRunes[:col])
					after := string(lineRunes[col:])
					beforeW, _ := MeasureText(font, before)

					RenderText(renderer, font, before, baseX, textY, textCol)
					curX := baseX + beforeW
					imeX := curX

					var cursorOffsetPx int32
					if pe.editingText != "" {
						compW, _ := MeasureText(font, pe.editingText)
						RenderText(renderer, font, pe.editingText, curX, textY, palette.imeText)
						renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
						renderer.RenderLine(curX, textY+fontH-2, curX+compW, textY+fontH-2)
						compRunes := []rune(pe.editingText)
						sIdx := clampInt(int(pe.editingStart), 0, len(compRunes))
						preW, _ := MeasureText(font, string(compRunes[:sIdx]))
						cursorOffsetPx = int32(preW)
						curX += compW
					} else if !pe.ReadOnly && (sdl.Ticks()/500)%2 == 0 {
						renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, 255)
						renderer.RenderLine(curX, textY+2, curX, textY+fontH-2)
					}
					RenderText(renderer, font, after, curX, textY, textCol)

					if app := QApp(); app != nil && !pe.ReadOnly {
						area := &sdl.Rect{
							X: int32(max(textArea.X+padX, imeX)),
							Y: int32(textY),
							W: 300,
							H: int32(fontH),
						}
						for _, win := range app.windows {
							if win.visible && win.sdlWindow != nil {
								win.sdlWindow.SetTextInputArea(area, cursorOffsetPx)
							}
						}
					}
				} else {
					RenderText(renderer, font, ln.text, baseX, textY, textCol)
				}

				curY += lineH
			}
			restoreClip(renderer, prevClip)
		}
	}

	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})
		sbCol := palette.scrollbar
		if pe.draggingVScroll || pe.vScrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}
	if hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: hTrack.X, Y: hTrack.Y, W: hTrack.W, H: hTrack.H})
		sbCol := palette.scrollbar
		if pe.draggingHScroll || pe.hScrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: hThumb.X, Y: hThumb.Y + 1, W: hThumb.W, H: hThumb.H - 2})
	}
	if vVis && hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: hTrack.Y, W: vTrack.W, H: hTrack.H})
	}

	if pe.focused && pe.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if pe.hovered && pe.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}
}

// 1136 Line.
func (pe *QPlainTextEdit) SetCodeFolding(enable bool) {
	pe.CodeFolding = enable
	if !enable {
		pe.foldedBlocks = make(map[int]bool)
	}
}

// 1144 Line.
func (pe *QPlainTextEdit) FoldBlock(blockIdx int) {
	if pe.foldedBlocks == nil {
		pe.foldedBlocks = make(map[int]bool)
	}
	pe.foldedBlocks[blockIdx] = true
}

// 1152 Line.
func (pe *QPlainTextEdit) UnfoldBlock(blockIdx int) {
	delete(pe.foldedBlocks, blockIdx)
}

// 1157 Line.
func (pe *QPlainTextEdit) ToggleFoldBlock(blockIdx int) {
	if pe.foldedBlocks[blockIdx] {
		pe.UnfoldBlock(blockIdx)
	} else {
		pe.FoldBlock(blockIdx)
	}
}

// 1166 Line.
func (pe *QPlainTextEdit) FoldAll() {
	ranges := pe.computeFoldRanges()
	if pe.foldedBlocks == nil {
		pe.foldedBlocks = make(map[int]bool)
	}
	for startBlk := range ranges {
		pe.foldedBlocks[startBlk] = true
	}
}

// 1177 Line.
func (pe *QPlainTextEdit) UnfoldAll() {
	pe.foldedBlocks = make(map[int]bool)
}

// 1182 Line.
func (pe *QPlainTextEdit) computeFoldRanges() map[int]int {
	ranges := make(map[int]int)
	if !pe.CodeFolding {
		return ranges
	}
	rawLines := strings.Split(string(pe.runes), "\n")
	n := len(rawLines)

	var braceStack []int
	for i, line := range rawLines {
		inStr := false
		for _, r := range line {
			if r == '"' || r == '`' {
				inStr = !inStr
			}
			if inStr {
				continue
			}
			if r == '{' {
				braceStack = append(braceStack, i)
			} else if r == '}' && len(braceStack) > 0 {
				startLine := braceStack[len(braceStack)-1]
				braceStack = braceStack[:len(braceStack)-1]
				if i > startLine {
					ranges[startLine] = i
				}
			}
		}
	}

	indentOf := func(s string) (int, bool) {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			return 0, false
		}
		cnt := 0
	loop:
		for _, r := range s {
			switch r {
			case ' ':
				cnt++
			case '\t':
				cnt += max(pe.TabStopSpaces, 2)
			default:
				break loop
			}
		}
		return cnt, true
	}

	for i := 0; i < n-1; i++ {
		if _, exists := ranges[i]; exists {
			continue
		}
		baseInd, ok := indentOf(rawLines[i])
		if !ok {
			continue
		}
		lastChild := -1
		for j := i + 1; j < n; j++ {
			ind, valid := indentOf(rawLines[j])
			if !valid {
				continue
			}
			if ind > baseInd {
				lastChild = j
			} else {
				break
			}
		}
		if lastChild > i {
			ranges[i] = lastChild
		}
	}
	return ranges
}
