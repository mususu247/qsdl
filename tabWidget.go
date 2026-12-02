package qsdl

import (
	"fmt"
	"math"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

// QTableCell はシグナル通知用の行・列座標です
type QTableCell struct {
	Row int
	Col int
}

// QTableWidgetItem はテーブルの各セルのデータを保持します
type QTableWidgetItem struct {
	Text      string
	Alignment QAlignment
	Editable  bool

	hasTextColor bool
	textColor    sdl.Color
	hasBgColor   bool
	bgColor      sdl.Color
}

func NewQTableWidgetItem(text string) *QTableWidgetItem {
	return &QTableWidgetItem{
		Text:      text,
		Alignment: AlignLeft | AlignVCenter,
		Editable:  true,
	}
}

func (it *QTableWidgetItem) SetText(text string) {
	it.Text = text
}

func (it *QTableWidgetItem) SetTextColor(r, g, b, a uint8) {
	it.textColor = sdl.Color{R: r, G: g, B: b, A: a}
	it.hasTextColor = true
}

func (it *QTableWidgetItem) SetBackgroundColor(r, g, b, a uint8) {
	it.bgColor = sdl.Color{R: r, G: g, B: b, A: a}
	it.hasBgColor = true
}

// QTableWidget は Qt の QTableWidget を再現した表ウィジェットです
type QTableWidget struct {
	QBaseWidget
	rows       int
	cols       int
	items      [][]*QTableWidgetItem
	hHeaders   []string
	vHeaders   []string
	colWidths  []float32
	rowHeights []float32

	showVHeader     bool
	showHHeader     bool
	headerHeight    float32
	vHeaderWidth    float32
	defaultColWidth float32
	defaultRowH     float32
	alternatingRows bool
	editable        bool

	currentRow int
	currentCol int
	hoveredRow int
	hoveredCol int
	focused    bool

	// セル編集状態
	editing       bool
	editRow       int
	editCol       int
	editRunes     []rune
	editCursor    int
	editCompText  string
	editCompStart int32
	editCompLen   int32

	// スクロール状態
	scrollX          float32
	scrollY          float32
	draggingScroll   bool
	scrollDragStartY float32
	scrollStartVal   float32
	scrollHovered    bool

	// ダブルクリック判定用
	lastClickTicks uint64
	lastClickRow   int
	lastClickCol   int

	// シグナル
	CellClicked        QSignal[QTableCell]
	CellDoubleClicked  QSignal[QTableCell]
	CellChanged        QSignal[QTableCell]
	CurrentCellChanged QSignal[QTableCell]
}

func NewQTableWidget(rows, cols int) *QTableWidget {
	if rows < 0 {
		rows = 0
	}
	if cols < 0 {
		cols = 0
	}
	tw := &QTableWidget{
		showVHeader:     true,
		showHHeader:     true,
		headerHeight:    30,
		vHeaderWidth:    44,
		defaultColWidth: 120,
		defaultRowH:     28,
		alternatingRows: true,
		editable:        true,
		currentRow:      -1,
		currentCol:      -1,
		hoveredRow:      -1,
		hoveredCol:      -1,
		lastClickRow:    -1,
		lastClickCol:    -1,
	}
	tw.SetRowCount(rows)
	tw.SetColumnCount(cols)
	return tw
}

func (t *QTableWidget) RowCount() int    { return t.rows }
func (t *QTableWidget) ColumnCount() int { return t.cols }

func (t *QTableWidget) SetRowCount(rows int) {
	if rows < 0 {
		rows = 0
	}
	newItems := make([][]*QTableWidgetItem, rows)
	newHeights := make([]float32, rows)
	newVHeaders := make([]string, rows)

	for r := 0; r < rows; r++ {
		newItems[r] = make([]*QTableWidgetItem, t.cols)
		if r < t.rows {
			copy(newItems[r], t.items[r])
			newHeights[r] = t.rowHeights[r]
			newVHeaders[r] = t.vHeaders[r]
		} else {
			newHeights[r] = t.defaultRowH
		}
	}
	t.rows = rows
	t.items = newItems
	t.rowHeights = newHeights
	t.vHeaders = newVHeaders

	if t.currentRow >= rows {
		t.currentRow = rows - 1
	}
}

func (t *QTableWidget) SetColumnCount(cols int) {
	if cols < 0 {
		cols = 0
	}
	newWidths := make([]float32, cols)
	newHHeaders := make([]string, cols)
	for c := 0; c < cols; c++ {
		if c < t.cols {
			newWidths[c] = t.colWidths[c]
			newHHeaders[c] = t.hHeaders[c]
		} else {
			newWidths[c] = t.defaultColWidth
		}
	}
	for r := 0; r < t.rows; r++ {
		newRow := make([]*QTableWidgetItem, cols)
		copy(newRow, t.items[r])
		t.items[r] = newRow
	}
	t.cols = cols
	t.colWidths = newWidths
	t.hHeaders = newHHeaders

	if t.currentCol >= cols {
		t.currentCol = cols - 1
	}
}

func (t *QTableWidget) SetHorizontalHeaderLabels(labels []string) {
	for i := 0; i < t.cols && i < len(labels); i++ {
		t.hHeaders[i] = labels[i]
	}
}

func (t *QTableWidget) SetVerticalHeaderLabels(labels []string) {
	for i := 0; i < t.rows && i < len(labels); i++ {
		t.vHeaders[i] = labels[i]
	}
}

func (t *QTableWidget) SetColumnWidth(col int, width float32) {
	if col >= 0 && col < t.cols && width >= 20 {
		t.colWidths[col] = width
	}
}

func (t *QTableWidget) SetRowHeight(row int, height float32) {
	if row >= 0 && row < t.rows && height >= 16 {
		t.rowHeights[row] = height
	}
}

func (t *QTableWidget) SetVerticalHeaderVisible(visible bool)   { t.showVHeader = visible }
func (t *QTableWidget) SetHorizontalHeaderVisible(visible bool) { t.showHHeader = visible }
func (t *QTableWidget) SetAlternatingRowColors(enable bool)     { t.alternatingRows = enable }
func (t *QTableWidget) SetEditable(editable bool)               { t.editable = editable }

func (t *QTableWidget) SetItem(row, col int, item *QTableWidgetItem) {
	if row >= 0 && row < t.rows && col >= 0 && col < t.cols {
		t.items[row][col] = item
	}
}

func (t *QTableWidget) Item(row, col int) *QTableWidgetItem {
	if row >= 0 && row < t.rows && col >= 0 && col < t.cols {
		return t.items[row][col]
	}
	return nil
}

func (t *QTableWidget) CurrentRow() int    { return t.currentRow }
func (t *QTableWidget) CurrentColumn() int { return t.currentCol }

func (t *QTableWidget) SetCurrentCell(row, col int) {
	if row < 0 || row >= t.rows || col < 0 || col >= t.cols {
		return
	}
	if t.editing && (t.editRow != row || t.editCol != col) {
		t.commitEdit(0)
	}
	if t.currentRow != row || t.currentCol != col {
		t.currentRow = row
		t.currentCol = col
		t.ensureCellVisible(row, col)
		t.CurrentCellChanged.Emit(QTableCell{Row: row, Col: col})
	}
}

func (t *QTableWidget) beginEdit(row, col int, winID sdl.WindowID) {
	if !t.editable || row < 0 || row >= t.rows || col < 0 || col >= t.cols {
		return
	}
	item := t.items[row][col]
	if item != nil && !item.Editable {
		return
	}
	t.editing = true
	t.editRow = row
	t.editCol = col
	initialText := ""
	if item != nil {
		initialText = item.Text
	}
	t.editRunes = []rune(initialText)
	t.editCursor = len(t.editRunes)
	t.editCompText = ""

	if app := QApp(); app != nil {
		if win := app.WindowByID(winID); win != nil {
			cellRect := t.cellScreenRect(row, col)
			win.StartTextInput(&sdl.Rect{
				X: int32(cellRect.X),
				Y: int32(cellRect.Y),
				W: int32(cellRect.W),
				H: int32(cellRect.H),
			})
		}
	}
}

func (t *QTableWidget) commitEdit(winID sdl.WindowID) {
	if !t.editing {
		return
	}
	r, c := t.editRow, t.editCol
	newText := string(t.editRunes)
	t.editing = false
	t.editCompText = ""

	if winID != 0 {
		if app := QApp(); app != nil {
			if win := app.WindowByID(winID); win != nil {
				win.StopTextInput()
			}
		}
	}

	if r >= 0 && r < t.rows && c >= 0 && c < t.cols {
		if t.items[r][c] == nil {
			t.items[r][c] = NewQTableWidgetItem(newText)
		} else {
			t.items[r][c].Text = newText
		}
		t.CellChanged.Emit(QTableCell{Row: r, Col: c})
	}
}

func (t *QTableWidget) cancelEdit(winID sdl.WindowID) {
	if !t.editing {
		return
	}
	t.editing = false
	t.editCompText = ""
	if winID != 0 {
		if app := QApp(); app != nil {
			if win := app.WindowByID(winID); win != nil {
				win.StopTextInput()
			}
		}
	}
}

func (t *QTableWidget) headerOffsets() (vHeadW, hHeadH float32) {
	if t.showVHeader {
		vHeadW = t.vHeaderWidth
	}
	if t.showHHeader {
		hHeadH = t.headerHeight
	}
	return vHeadW, hHeadH
}

func (t *QTableWidget) totalContentSize() (totalW, totalH float32) {
	for _, w := range t.colWidths {
		totalW += w
	}
	for _, h := range t.rowHeights {
		totalH += h
	}
	return totalW, totalH
}

func (t *QTableWidget) cellScreenRect(row, col int) QRect {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	x := bounds.X + vHeadW - t.scrollX
	for c := 0; c < col && c < t.cols; c++ {
		x += t.colWidths[c]
	}
	y := bounds.Y + hHeadH - t.scrollY
	for r := 0; r < row && r < t.rows; r++ {
		y += t.rowHeights[r]
	}
	var w, h float32
	if col >= 0 && col < t.cols {
		w = t.colWidths[col]
	}
	if row >= 0 && row < t.rows {
		h = t.rowHeights[row]
	}
	return QRect{X: x, Y: y, W: w, H: h}
}

func (t *QTableWidget) ensureCellVisible(row, col int) {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0
	viewW := max(bounds.W-vHeadW-sbW, 0)
	viewH := max(bounds.H-hHeadH, 0)

	var cellX, cellW float32
	for c := 0; c < col; c++ {
		cellX += t.colWidths[c]
	}
	if col < t.cols {
		cellW = t.colWidths[col]
	}
	if cellX < t.scrollX {
		t.scrollX = cellX
	} else if cellX+cellW > t.scrollX+viewW {
		t.scrollX = cellX + cellW - viewW
	}

	var cellY, cellH float32
	for r := 0; r < row; r++ {
		cellY += t.rowHeights[r]
	}
	if row < t.rows {
		cellH = t.rowHeights[row]
	}
	if cellY < t.scrollY {
		t.scrollY = cellY
	} else if cellY+cellH > t.scrollY+viewH {
		t.scrollY = cellY + cellH - viewH
	}
	t.clampScroll()
}

func (t *QTableWidget) clampScroll() {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0
	viewW := max(bounds.W-vHeadW-sbW, 0)
	viewH := max(bounds.H-hHeadH, 0)
	totalW, totalH := t.totalContentSize()

	maxX := max(totalW-viewW, 0)
	maxY := max(totalH-viewH, 0)
	if t.scrollX < 0 {
		t.scrollX = 0
	} else if t.scrollX > maxX {
		t.scrollX = maxX
	}
	if t.scrollY < 0 {
		t.scrollY = 0
	} else if t.scrollY > maxY {
		t.scrollY = maxY
	}
}

func (t *QTableWidget) cellAt(px, py float32) (row, col int) {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0

	dataRect := QRect{
		X: bounds.X + vHeadW,
		Y: bounds.Y + hHeadH,
		W: max(bounds.W-vHeadW-sbW, 0),
		H: max(bounds.H-hHeadH, 0),
	}
	if !dataRect.Contains(px, py) {
		return -1, -1
	}

	relX := (px - dataRect.X) + t.scrollX
	relY := (py - dataRect.Y) + t.scrollY

	col = -1
	accX := float32(0)
	for c, w := range t.colWidths {
		if relX >= accX && relX < accX+w {
			col = c
			break
		}
		accX += w
	}

	row = -1
	accY := float32(0)
	for r, h := range t.rowHeights {
		if relY >= accY && relY < accY+h {
			row = r
			break
		}
		accY += h
	}
	return row, col
}
func (t *QTableWidget) scrollBarMetrics() (visible bool, trackRect, thumbRect QRect, maxScrollY float32) {
	bounds := t.GetBounds()
	_, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0
	viewH := max(bounds.H-hHeadH, 0)
	_, totalH := t.totalContentSize()
	if totalH <= viewH || viewH <= 0 {
		return false, QRect{}, QRect{}, 0
	}
	maxScrollY = totalH - viewH
	trackRect = QRect{
		X: bounds.X + bounds.W - sbW - 1,
		Y: bounds.Y + hHeadH + 1,
		W: sbW,
		H: max(viewH-2, 0),
	}
	thumbH := max(trackRect.H*(viewH/totalH), 24)
	if thumbH > trackRect.H {
		thumbH = trackRect.H
	}
	ratio := float32(0)
	if maxScrollY > 0 {
		ratio = min(max(t.scrollY/maxScrollY, 0), 1)
	}
	thumbRect = QRect{
		X: trackRect.X,
		Y: trackRect.Y + (trackRect.H-thumbH)*ratio,
		W: trackRect.W,
		H: thumbH,
	}
	return true, trackRect, thumbRect, maxScrollY
}
func (t *QTableWidget) HandleEvent(event *sdl.Event) bool {
	bounds := t.GetBounds()
	sbVis, sbTrack, sbThumb, sbMaxY := t.scrollBarMetrics()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		t.scrollHovered = sbVis && sbTrack.Contains(me.X, me.Y)
		if t.draggingScroll && sbVis {
			movable := sbTrack.H - sbThumb.H
			if movable > 0 {
				delta := me.Y - t.scrollDragStartY
				t.scrollY = min(max(t.scrollStartVal+(delta/movable)*sbMaxY, 0), sbMaxY)
			}
			return true
		}
		t.hoveredRow, t.hoveredCol = t.cellAt(me.X, me.Y)
		return false
	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if sbVis && sbTrack.Contains(be.X, be.Y) {
				t.focused = true
				if sbThumb.Contains(be.X, be.Y) {
					t.draggingScroll = true
					t.scrollDragStartY = be.Y
					t.scrollStartVal = t.scrollY
				} else if movable := sbTrack.H - sbThumb.H; movable > 0 {
					ratio := min(max((be.Y-sbThumb.H/2-sbTrack.Y)/movable, 0), 1)
					t.scrollY = ratio * sbMaxY
					t.draggingScroll = true
					t.scrollDragStartY = be.Y
					t.scrollStartVal = t.scrollY
				}
				return true
			}
			if bounds.Contains(be.X, be.Y) {
				t.focused = true
				r, c := t.cellAt(be.X, be.Y)
				if r >= 0 && c >= 0 {
					if t.editing && (t.editRow != r || t.editCol != c) {
						t.commitEdit(be.WindowID)
					}
					t.SetCurrentCell(r, c)
					t.CellClicked.Emit(QTableCell{Row: r, Col: c})
					now := sdl.Ticks()
					if r == t.lastClickRow && c == t.lastClickCol && now-t.lastClickTicks <= 400 {
						t.CellDoubleClicked.Emit(QTableCell{Row: r, Col: c})
						t.beginEdit(r, c, be.WindowID)
						t.lastClickTicks = 0
					} else {
						t.lastClickTicks = now
						t.lastClickRow = r
						t.lastClickCol = c
					}
				}
				return true
			}
			if t.editing {
				t.commitEdit(be.WindowID)
			}
			t.focused = false
		}
		return false
	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && t.draggingScroll {
			t.draggingScroll = false
			return true
		}
	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || t.focused {
			t.scrollY -= we.Y * t.defaultRowH * 2
			t.scrollX += we.X * 40
			t.clampScroll()
			return true
		}
	case sdl.EVENT_TEXT_EDITING:
		if t.editing {
			ee := event.TextEditingEvent()
			t.editCompText = ee.Text
			t.editCompStart = ee.Start
			t.editCompLen = ee.Length
			return true
		}
	case sdl.EVENT_TEXT_INPUT:
		if t.editing {
			te := event.TextInputEvent()
			t.editCompText = ""
			ins := []rune(te.Text)
			next := make([]rune, 0, len(t.editRunes)+len(ins))
			next = append(next, t.editRunes[:t.editCursor]...)
			next = append(next, ins...)
			next = append(next, t.editRunes[t.editCursor:]...)
			t.editRunes = next
			t.editCursor += len(ins)
			return true
		}
	case sdl.EVENT_KEY_DOWN:
		if !t.focused {
			return false
		}
		ke := event.KeyboardEvent()
		// セル編集中のキー操作
		if t.editing {
			if t.editCompText != "" {
				return true
			}
			ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
			if ctrl && ke.Key == sdl.K_V {
				if clip, err := sdl.GetClipboardText(); err == nil && clip != "" {
					clean := strings.ReplaceAll(strings.ReplaceAll(clip, "\r\n", ""), "\n", "")
					ins := []rune(clean)
					next := make([]rune, 0, len(t.editRunes)+len(ins))
					next = append(next, t.editRunes[:t.editCursor]...)
					next = append(next, ins...)
					next = append(next, t.editRunes[t.editCursor:]...)
					t.editRunes = next
					t.editCursor += len(ins)
				}
				return true
			}
			switch ke.Key {
			case sdl.K_LEFT:
				if t.editCursor > 0 {
					t.editCursor--
				}
			case sdl.K_RIGHT:
				if t.editCursor < len(t.editRunes) {
					t.editCursor++
				}
			case sdl.K_HOME:
				t.editCursor = 0
			case sdl.K_END:
				t.editCursor = len(t.editRunes)
			case sdl.K_BACKSPACE:
				if t.editCursor > 0 {
					t.editRunes = append(t.editRunes[:t.editCursor-1], t.editRunes[t.editCursor:]...)
					t.editCursor--
				}
			case sdl.K_DELETE:
				if t.editCursor < len(t.editRunes) {
					t.editRunes = append(t.editRunes[:t.editCursor], t.editRunes[t.editCursor+1:]...)
				}
			case sdl.K_RETURN, sdl.K_KP_ENTER:
				t.commitEdit(ke.WindowID)
			case sdl.K_ESCAPE:
				t.cancelEdit(ke.WindowID)
			}
			return true
		}
		// 通常選択中のナビゲーション
		if t.rows > 0 && t.cols > 0 {
			r := max(t.currentRow, 0)
			c := max(t.currentCol, 0)
			switch ke.Key {
			case sdl.K_UP:
				t.SetCurrentCell(max(r-1, 0), c)
				return true
			case sdl.K_DOWN:
				t.SetCurrentCell(min(r+1, t.rows-1), c)
				return true
			case sdl.K_LEFT:
				t.SetCurrentCell(r, max(c-1, 0))
				return true
			case sdl.K_RIGHT:
				t.SetCurrentCell(r, min(c+1, t.cols-1))
				return true
			case sdl.K_F2, sdl.K_RETURN, sdl.K_KP_ENTER:
				t.beginEdit(r, c, ke.WindowID)
				return true
			}
		}
	}
	return false
}
func (t *QTableWidget) Draw(renderer *sdl.Renderer) {
	bounds := t.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	font := t.ResolveFont()
	vHeadW, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0
	// 1. 全体背景
	bg := palette.surface
	if t.hasBackgroundColor {
		bg = t.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	dataX := bounds.X + vHeadW
	dataY := bounds.Y + hHeadH
	dataW := max(bounds.W-vHeadW-sbW, 0)
	dataH := max(bounds.H-hHeadH, 0)
	prevClip, _ := renderer.ClipRect()
	// 2. データセルの描画
	if dataW > 0 && dataH > 0 {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(dataX),
			Y: int32(dataY),
			W: int32(dataW),
			H: int32(dataH),
		})
		curY := dataY - t.scrollY
		for r := 0; r < t.rows; r++ {
			rowH := t.rowHeights[r]
			if curY+rowH < dataY {
				curY += rowH
				continue
			}
			if curY > dataY+dataH {
				break
			}
			curX := dataX - t.scrollX
			for c := 0; c < t.cols; c++ {
				colW := t.colWidths[c]
				if curX+colW < dataX {
					curX += colW
					continue
				}
				if curX > dataX+dataW {
					break
				}
				cellRect := &sdl.FRect{X: curX, Y: curY, W: colW, H: rowH}
				item := t.items[r][c]
				isSelected := r == t.currentRow && c == t.currentCol
				isHovered := r == t.hoveredRow && c == t.hoveredCol
				// セル背景色
				cellBg := bg
				if t.alternatingRows && r%2 == 1 {
					cellBg = palette.window
				}
				if item != nil && item.hasBgColor {
					cellBg = item.bgColor
				}
				if isSelected {
					cellBg = palette.selection
				} else if isHovered {
					cellBg = palette.buttonHover
				}
				renderer.SetDrawColor(cellBg.R, cellBg.G, cellBg.B, cellBg.A)
				renderer.RenderFillRect(cellRect)
				// グリッド線
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 140)
				renderer.RenderRect(cellRect)
				// 選択枠強調
				if isSelected {
					renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
					renderer.RenderRect(cellRect)
				}
				// セル内容の描画（編集中セル vs 通常セル）
				if t.editing && t.editRow == r && t.editCol == c {
					t.drawEditingCell(renderer, font, *cellRect, palette)
				} else if font != nil && item != nil && item.Text != "" {
					padX := float32(6)
					availW := max(colW-(padX*2), 0)
					dispText := ElideTextTTF(font, item.Text, availW)
					tw, th := MeasureText(font, dispText)
					tx := curX + padX
					if (item.Alignment & AlignHCenter) != 0 {
						tx = curX + (colW-tw)/2
					} else if (item.Alignment & AlignRight) != 0 {
						tx = curX + colW - padX - tw
					}
					ty := curY + (rowH-th)/2
					tc := palette.text
					if item.hasTextColor {
						tc = item.textColor
					} else if t.hasTextColor {
						tc = t.textColor
					}
					RenderText(renderer, font, dispText, tx, ty, tc)
				}
				curX += colW
			}
			curY += rowH
		}
	}
	// 3. 水平ヘッダー（列見出し）の描画
	if t.showHHeader && hHeadH > 0 && dataW > 0 {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(dataX),
			Y: int32(bounds.Y),
			W: int32(dataW),
			H: int32(hHeadH),
		})
		curX := dataX - t.scrollX
		for c := 0; c < t.cols; c++ {
			colW := t.colWidths[c]
			if curX+colW >= dataX && curX <= dataX+dataW {
				hRect := &sdl.FRect{X: curX, Y: bounds.Y, W: colW, H: hHeadH}
				renderer.SetDrawColor(palette.button.R, palette.button.G, palette.button.B, palette.button.A)
				renderer.RenderFillRect(hRect)
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
				renderer.RenderRect(hRect)
				if font != nil && t.hHeaders[c] != "" {
					title := ElideTextTTF(font, t.hHeaders[c], max(colW-12, 0))
					tw, th := MeasureText(font, title)
					RenderText(renderer, font, title, curX+(colW-tw)/2, bounds.Y+(hHeadH-th)/2, palette.text)
				}
			}
			curX += colW
		}
	}
	// 4. 垂直ヘッダー（行番号）の描画
	if t.showVHeader && vHeadW > 0 && dataH > 0 {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(bounds.X),
			Y: int32(dataY),
			W: int32(vHeadW),
			H: int32(dataH),
		})
		curY := dataY - t.scrollY
		for r := 0; r < t.rows; r++ {
			rowH := t.rowHeights[r]
			if curY+rowH >= dataY && curY <= dataY+dataH {
				vRect := &sdl.FRect{X: bounds.X, Y: curY, W: vHeadW, H: rowH}
				renderer.SetDrawColor(palette.button.R, palette.button.G, palette.button.B, palette.button.A)
				renderer.RenderFillRect(vRect)
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
				renderer.RenderRect(vRect)
				label := t.vHeaders[r]
				if label == "" {
					label = fmt.Sprintf("%d", r+1)
				}
				if font != nil {
					tw, th := MeasureText(font, label)
					RenderText(renderer, font, label, bounds.X+(vHeadW-tw)/2, curY+(rowH-th)/2, palette.text)
				}
			}
			curY += rowH
		}
	}
	// 左上コーナーヘッダー
	if t.showHHeader && t.showVHeader {
		renderer.SetClipRect(nil)
		corner := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: vHeadW, H: hHeadH}
		renderer.SetDrawColor(palette.button.R, palette.button.G, palette.button.B, palette.button.A)
		renderer.RenderFillRect(corner)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(corner)
	}
	if prevClip.W > 0 && prevClip.H > 0 {
		renderer.SetClipRect(&prevClip)
	} else {
		renderer.SetClipRect(nil)
	}
	// 5. 縦スクロールバーの描画
	if sbVis, sbTrack, sbThumb, _ := t.scrollBarMetrics(); sbVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: sbTrack.X, Y: sbTrack.Y, W: sbTrack.W, H: sbTrack.H})
		sbColor := palette.scrollbar
		if t.draggingScroll || t.scrollHovered {
			sbColor = palette.hoverBorder
		}
		renderer.SetDrawColor(sbColor.R, sbColor.G, sbColor.B, sbColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: sbThumb.X + 1, Y: sbThumb.Y, W: sbThumb.W - 2, H: sbThumb.H})
	}
	// 6. 外枠線（フォーカス時はアクセントカラー）
	outerBorder := palette.border
	if t.focused {
		outerBorder = palette.accent
	}
	renderer.SetDrawColor(outerBorder.R, outerBorder.G, outerBorder.B, outerBorder.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}
func (t *QTableWidget) drawEditingCell(renderer *sdl.Renderer, font *ttf.Font, cellRect sdl.FRect, palette qThemePalette) {
	renderer.SetDrawColor(palette.surface.R, palette.surface.G, palette.surface.B, 255)
	renderer.RenderFillRect(&cellRect)
	renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
	renderer.RenderRect(&cellRect)
	renderer.RenderRect(&sdl.FRect{X: cellRect.X + 1, Y: cellRect.Y + 1, W: cellRect.W - 2, H: cellRect.H - 2})
	if font == nil {
		return
	}

	const padX float32 = 5
	fontH := float32(font.Height())
	textY := cellRect.Y + (cellRect.H-fontH)/2
	before := string(t.editRunes[:t.editCursor])
	after := string(t.editRunes[t.editCursor:])
	beforeW, _ := MeasureText(font, before)
	compW, _ := MeasureText(font, t.editCompText)
	curX := cellRect.X + padX
	RenderText(renderer, font, before, curX, textY, palette.text)
	curX += beforeW
	imeX := curX

	var cursorOffsetPx int32
	if t.editCompText != "" {
		RenderText(renderer, font, t.editCompText, curX, textY, palette.imeText)
		lineY := textY + fontH - 2
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
		renderer.RenderLine(curX, lineY, curX+compW, lineY)
		compRunes := []rune(t.editCompText)
		sIdx := clampInt(int(t.editCompStart), 0, len(compRunes))
		preW, _ := MeasureText(font, string(compRunes[:sIdx]))
		cursorOffsetPx = int32(preW)
		curX += compW
	} else if (sdl.Ticks()/500)%2 == 0 {
		renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, 255)
		renderer.RenderLine(curX, textY+2, curX, textY+fontH-2)
	}

	RenderText(renderer, font, after, curX, textY, palette.text)
	if app := QApp(); app != nil {
		area := &sdl.Rect{
			X: int32(math.Max(float64(cellRect.X+padX), float64(imeX))),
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
}
