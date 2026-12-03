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

	currentRow    int
	currentCol    int
	selAnchorRow  int // 範囲選択の始点行（-1 = 単一セル選択）
	selAnchorCol  int // 範囲選択の始点列
	selectingDrag bool
	hoveredRow    int
	hoveredCol    int
	focused       bool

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
	scrollX           float32
	scrollY           float32
	draggingScroll    bool
	scrollDragStartY  float32
	scrollStartVal    float32
	scrollHovered     bool
	draggingHScroll   bool
	hScrollDragStartX float32
	hScrollStartVal   float32
	hScrollHovered    bool

	// ダブルクリック判定用
	lastClickTicks uint64
	lastClickRow   int
	lastClickCol   int

	// シグナル
	CellClicked        QSignal[QTableCell]
	CellDoubleClicked  QSignal[QTableCell]
	CellChanged        QSignal[QTableCell]
	CurrentCellChanged QSignal[QTableCell]

	hoveredColDivider  int     // ホバー中の列境界インデックス（-1 = なし）
	resizingCol        int     // ドラッグ中の列インデックス（-1 = なし）
	resizeStartX       float32 // ドラッグ開始時のマウスX座標
	resizeStartWidth   float32 // ドラッグ開始時の列幅
	cursorEW           *sdl.Cursor
	cursorDefault      *sdl.Cursor
	resizeCursorActive bool
}

func NewQTableWidget(rows, cols int) *QTableWidget {
	if rows < 0 {
		rows = 0
	}
	if cols < 0 {
		cols = 0
	}
	cEW, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_EW_RESIZE)
	cDef, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_DEFAULT)

	tw := &QTableWidget{
		showVHeader:       true,
		showHHeader:       true,
		headerHeight:      30,
		vHeaderWidth:      44,
		defaultColWidth:   120,
		defaultRowH:       28,
		alternatingRows:   true,
		editable:          true,
		currentRow:        -1,
		currentCol:        -1,
		selAnchorRow:      -1,
		selAnchorCol:      -1,
		hoveredRow:        -1,
		hoveredCol:        -1,
		lastClickRow:      -1,
		lastClickCol:      -1,
		hoveredColDivider: -1,
		resizingCol:       -1,
		cursorEW:          cEW,
		cursorDefault:     cDef,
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

		if t.editable {
			if app := QApp(); app != nil {
				cellRect := t.cellScreenRect(row, col)
				area := &sdl.Rect{
					X: int32(cellRect.X),
					Y: int32(cellRect.Y),
					W: int32(cellRect.W),
					H: int32(cellRect.H),
				}
				for _, win := range app.windows {
					if win.visible && win.sdlWindow != nil {
						win.StartTextInput(area)
					}
				}
			}
		}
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

func (t *QTableWidget) clampScroll() {
	_, _, _, maxY, _, _, _, maxX := t.bothScrollBarMetrics()
	t.scrollX = clampFloat32(t.scrollX, 0, maxX)
	t.scrollY = clampFloat32(t.scrollY, 0, maxY)
}

func (t *QTableWidget) cellAt(px, py float32) (row, col int) {
	dataRect := t.dataViewportRect()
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

// headerColDividerAt は水平ヘッダー上の列境界インデックス（col の右端）を返します（該当なしは -1）
func (t *QTableWidget) headerColDividerAt(px, py float32) int {
	if !t.showHHeader {
		return -1
	}
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	const sbW float32 = 10.0

	headerRect := QRect{
		X: bounds.X + vHeadW,
		Y: bounds.Y,
		W: max(bounds.W-vHeadW-sbW, 0),
		H: hHeadH,
	}
	if !headerRect.Contains(px, py) {
		return -1
	}

	const hitHalfW float32 = 4.0
	curX := headerRect.X - t.scrollX
	for c, w := range t.colWidths {
		dividerX := curX + w
		if px >= dividerX-hitHalfW && px <= dividerX+hitHalfW {
			return c
		}
		curX = dividerX
	}
	return -1
}

func (t *QTableWidget) updateResizeCursor(active bool) {
	if active && !t.resizeCursorActive {
		if t.cursorEW != nil {
			sdl.SetCursor(t.cursorEW)
			t.resizeCursorActive = true
		}
	} else if !active && t.resizeCursorActive {
		if t.cursorDefault != nil {
			sdl.SetCursor(t.cursorDefault)
		}
		t.resizeCursorActive = false
	}
}

func (t *QTableWidget) bothScrollBarMetrics() (vVis bool, vTrack, vThumb QRect, maxY float32, hVis bool, hTrack, hThumb QRect, maxX float32) {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	const sbSize float32 = 10.0

	rawViewW := max(bounds.W-vHeadW, 0)
	rawViewH := max(bounds.H-hHeadH, 0)
	totalW, totalH := t.totalContentSize()

	// 1. まず仮判定し、もう片方のバーが出現することで領域が狭まるケースも考慮して確定する
	vVis = totalH > rawViewH && rawViewH > sbSize
	hVis = totalW > rawViewW && rawViewW > sbSize
	if vVis && totalW > max(rawViewW-sbSize, 0) {
		hVis = true
	}
	if hVis && totalH > max(rawViewH-sbSize, 0) {
		vVis = true
	}

	viewW := rawViewW
	if vVis {
		viewW = max(viewW-sbSize, 0)
	}
	viewH := rawViewH
	if hVis {
		viewH = max(viewH-sbSize, 0)
	}

	if vVis && viewH > 0 {
		maxY = max(totalH-viewH, 0)
		vTrack = QRect{
			X: bounds.X + bounds.W - sbSize - 1,
			Y: bounds.Y + hHeadH + 1,
			W: sbSize,
			H: max(viewH-2, 0),
		}
		thumbH := clampFloat32(vTrack.H*(viewH/totalH), 24, vTrack.H)
		ratio := float32(0)
		if maxY > 0 {
			ratio = clampFloat32(t.scrollY/maxY, 0, 1)
		}
		vThumb = QRect{
			X: vTrack.X,
			Y: vTrack.Y + (vTrack.H-thumbH)*ratio,
			W: vTrack.W,
			H: thumbH,
		}
	}

	if hVis && viewW > 0 {
		maxX = max(totalW-viewW, 0)
		hTrack = QRect{
			X: bounds.X + vHeadW + 1,
			Y: bounds.Y + bounds.H - sbSize - 1,
			W: max(viewW-2, 0),
			H: sbSize,
		}
		thumbW := clampFloat32(hTrack.W*(viewW/totalW), 24, hTrack.W)
		ratio := float32(0)
		if maxX > 0 {
			ratio = clampFloat32(t.scrollX/maxX, 0, 1)
		}
		hThumb = QRect{
			X: hTrack.X + (hTrack.W-thumbW)*ratio,
			Y: hTrack.Y,
			W: thumbW,
			H: hTrack.H,
		}
	}

	return vVis, vTrack, vThumb, maxY, hVis, hTrack, hThumb, maxX
}

func (t *QTableWidget) dataViewportRect() QRect {
	bounds := t.GetBounds()
	vHeadW, hHeadH := t.headerOffsets()
	vVis, _, _, _, hVis, _, _, _ := t.bothScrollBarMetrics()
	const sbSize float32 = 10.0

	w := max(bounds.W-vHeadW, 0)
	h := max(bounds.H-hHeadH, 0)
	if vVis {
		w = max(w-sbSize, 0)
	}
	if hVis {
		h = max(h-sbSize, 0)
	}
	return QRect{
		X: bounds.X + vHeadW,
		Y: bounds.Y + hHeadH,
		W: w,
		H: h,
	}
}

func (t *QTableWidget) ensureCellVisible(row, col int) {
	vp := t.dataViewportRect()

	var cellX, cellW float32
	for c := 0; c < col; c++ {
		cellX += t.colWidths[c]
	}
	if col < t.cols {
		cellW = t.colWidths[col]
	}
	if cellX < t.scrollX {
		t.scrollX = cellX
	} else if cellX+cellW > t.scrollX+vp.W {
		t.scrollX = cellX + cellW - vp.W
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
	} else if cellY+cellH > t.scrollY+vp.H {
		t.scrollY = cellY + cellH - vp.H
	}
	t.clampScroll()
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
	vVis, vTrack, vThumb, vMaxY, hVis, hTrack, hThumb, hMaxX := t.bothScrollBarMetrics()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()

		if t.selectingDrag && !t.editing {
			if r, c := t.cellAt(me.X, me.Y); r >= 0 && c >= 0 {
				if t.currentRow != r || t.currentCol != c {
					t.currentRow = r
					t.currentCol = c
					t.ensureCellVisible(r, c)
					t.CurrentCellChanged.Emit(QTableCell{Row: r, Col: c})
				}
			}
			return true
		}

		if t.resizingCol >= 0 && t.resizingCol < t.cols {
			delta := me.X - t.resizeStartX
			t.colWidths[t.resizingCol] = max(t.resizeStartWidth+delta, 30.0)
			t.clampScroll()
			return true
		}

		t.hoveredColDivider = t.headerColDividerAt(me.X, me.Y)
		t.updateResizeCursor(t.hoveredColDivider >= 0)

		t.scrollHovered = vVis && vTrack.Contains(me.X, me.Y)
		t.hScrollHovered = hVis && hTrack.Contains(me.X, me.Y)

		if t.draggingScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - t.scrollDragStartY
				t.scrollY = clampFloat32(t.scrollStartVal+(delta/movable)*vMaxY, 0, vMaxY)
			}
			return true
		}
		if t.draggingHScroll && hVis {
			if movable := hTrack.W - hThumb.W; movable > 0 {
				delta := me.X - t.hScrollDragStartX
				t.scrollX = clampFloat32(t.hScrollStartVal+(delta/movable)*hMaxX, 0, hMaxX)
			}
			return true
		}

		t.hoveredRow, t.hoveredCol = t.cellAt(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {

			// ヘッダーの列境界クリックを最優先で判定
			if divCol := t.headerColDividerAt(be.X, be.Y); divCol >= 0 {
				t.focused = true
				if t.editing {
					t.commitEdit(be.WindowID)
				}
				t.resizingCol = divCol
				t.resizeStartX = be.X
				t.resizeStartWidth = t.colWidths[divCol]
				t.updateResizeCursor(true)
				return true
			}

			// 縦スクロールバーのクリック
			if vVis && vTrack.Contains(be.X, be.Y) {
				t.focused = true
				if vThumb.Contains(be.X, be.Y) {
					t.draggingScroll = true
					t.scrollDragStartY = be.Y
					t.scrollStartVal = t.scrollY
				} else if movable := vTrack.H - vThumb.H; movable > 0 {
					ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
					t.scrollY = ratio * vMaxY
					t.draggingScroll = true
					t.scrollDragStartY = be.Y
					t.scrollStartVal = t.scrollY
				}
				return true
			}

			// 横スクロールバーのクリック
			if hVis && hTrack.Contains(be.X, be.Y) {
				t.focused = true
				if hThumb.Contains(be.X, be.Y) {
					t.draggingHScroll = true
					t.hScrollDragStartX = be.X
					t.hScrollStartVal = t.scrollX
				} else if movable := hTrack.W - hThumb.W; movable > 0 {
					ratio := clampFloat32((be.X-hThumb.W/2-hTrack.X)/movable, 0, 1)
					t.scrollX = ratio * hMaxX
					t.draggingHScroll = true
					t.hScrollDragStartX = be.X
					t.hScrollStartVal = t.scrollX
				}
				return true
			}

			// EVENT_MOUSE_BUTTON_DOWN のセルクリック処理
			if bounds.Contains(be.X, be.Y) {
				t.focused = true
				r, c := t.cellAt(be.X, be.Y)
				if r >= 0 && c >= 0 {
					if t.editing && t.editRow == r && t.editCol == c {
						return true
					}
					if t.editing {
						t.commitEdit(be.WindowID)
					}

					shift := (sdl.GetModState() & sdl.KMOD_SHIFT) != 0
					if shift && t.currentRow >= 0 && t.currentCol >= 0 {
						if t.selAnchorRow < 0 {
							t.selAnchorRow = t.currentRow
							t.selAnchorCol = t.currentCol
						}
					} else {
						t.selAnchorRow = r
						t.selAnchorCol = c
					}

					t.SetCurrentCell(r, c)
					t.selectingDrag = true
					t.CellClicked.Emit(QTableCell{Row: r, Col: c})

					now := sdl.Ticks()
					if !shift && r == t.lastClickRow && c == t.lastClickCol && now-t.lastClickTicks <= 400 {
						t.selectingDrag = false
						t.selAnchorRow = -1
						t.selAnchorCol = -1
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
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			if t.selectingDrag {
				t.selectingDrag = false
				if t.selAnchorRow == t.currentRow && t.selAnchorCol == t.currentCol {
					t.selAnchorRow = -1
					t.selAnchorCol = -1
				}
				return true
			}

			if t.resizingCol >= 0 {
				t.resizingCol = -1
				t.updateResizeCursor(t.hoveredColDivider >= 0)
				return true
			}
			if t.draggingScroll || t.draggingHScroll {
				t.draggingScroll = false
				t.draggingHScroll = false
				return true
			}
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || t.focused {
			// Shiftキーを押しながらのホイール操作も横スクロールに割り当て
			if (sdl.GetModState() & sdl.KMOD_SHIFT) != 0 {
				t.scrollX -= we.Y * 40
			} else {
				t.scrollY -= we.Y * t.defaultRowH * 2
				t.scrollX += we.X * 40
			}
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
		if !t.focused {
			return false
		}
		// セル選択中に直接文字を打ち始めた場合も自動で編集モードに入る
		if !t.editing && t.currentRow >= 0 && t.currentCol >= 0 {
			t.beginEdit(t.currentRow, t.currentCol, event.TextInputEvent().WindowID)
			t.editRunes = nil
			t.editCursor = 0
		}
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

		// 通常選択中のショートカット＆ナビゲーション
		if t.rows > 0 && t.cols > 0 {
			ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
			shift := (ke.Mod & sdl.KMOD_SHIFT) != 0

			if ctrl {
				switch ke.Key {
				case sdl.K_A:
					t.selAnchorRow = 0
					t.selAnchorCol = 0
					t.currentRow = t.rows - 1
					t.currentCol = t.cols - 1
					return true
				case sdl.K_C:
					t.copySelectionToClipboard()
					return true
				case sdl.K_X:
					t.copySelectionToClipboard()
					t.clearSelectionCells()
					return true
				case sdl.K_V:
					t.pasteFromClipboard()
					return true
				}
			}

			r := max(t.currentRow, 0)
			c := max(t.currentCol, 0)

			moveCell := func(nextR, nextC int) {
				if shift {
					if t.selAnchorRow < 0 {
						t.selAnchorRow = r
						t.selAnchorCol = c
					}
				} else {
					t.selAnchorRow = -1
					t.selAnchorCol = -1
				}
				t.SetCurrentCell(nextR, nextC)
			}

			switch ke.Key {
			case sdl.K_UP:
				moveCell(max(r-1, 0), c)
				return true
			case sdl.K_DOWN:
				moveCell(min(r+1, t.rows-1), c)
				return true
			case sdl.K_LEFT:
				moveCell(r, max(c-1, 0))
				return true
			case sdl.K_RIGHT:
				moveCell(r, min(c+1, t.cols-1))
				return true
			case sdl.K_DELETE, sdl.K_BACKSPACE:
				t.clearSelectionCells()
				return true
			case sdl.K_F2, sdl.K_RETURN, sdl.K_KP_ENTER:
				t.selAnchorRow = -1
				t.selAnchorCol = -1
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
				isSelected := t.isCellSelected(r, c)
				isActiveCell := r == t.currentRow && c == t.currentCol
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
					cellBg = palette.accent
				} else if isHovered {
					cellBg = palette.buttonHover
				}
				renderer.SetDrawColor(cellBg.R, cellBg.G, cellBg.B, cellBg.A)
				renderer.RenderFillRect(cellRect)

				// グリッド線（選択範囲内は少し明るい区切り線にして境界が分かるようにする）
				if isSelected {
					renderer.SetDrawColor(255, 255, 255, 70)
				} else {
					renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 140)
				}
				renderer.RenderRect(cellRect)

				// アクティブ起点セルの内枠強調
				if isActiveCell {
					renderer.SetDrawColor(selectionTextColor().R, selectionTextColor().G, selectionTextColor().B, 180)
					renderer.RenderRect(&sdl.FRect{X: curX + 1, Y: curY + 1, W: colW - 2, H: rowH - 2})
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
					if isSelected {
						tc = selectionTextColor()
					} else if item.hasTextColor {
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
		// 列境界リサイズ中のガイドライン表示
		activeDiv := t.resizingCol
		if activeDiv < 0 {
			activeDiv = t.hoveredColDivider
		}
		if activeDiv >= 0 && activeDiv < t.cols {
			divX := dataX - t.scrollX
			for c := 0; c <= activeDiv; c++ {
				divX += t.colWidths[c]
			}
			if divX >= dataX && divX <= dataX+dataW {
				renderer.SetClipRect(nil)
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
				// ドラッグ中はテーブル下端までガイドラインを伸ばし、ホバー中はヘッダーのみ強調
				guideBottom := bounds.Y + hHeadH
				if t.resizingCol >= 0 {
					guideBottom = bounds.Y + bounds.H
				}
				renderer.RenderLine(divX, bounds.Y, divX, guideBottom)
				renderer.RenderLine(divX-1, bounds.Y, divX-1, guideBottom)
			}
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

	// 5. 縦・横スクロールバーの描画
	vVis, vTrack, vThumb, _, hVis, hTrack, hThumb, _ := t.bothScrollBarMetrics()
	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})
		sbColor := palette.scrollbar
		if t.draggingScroll || t.scrollHovered {
			sbColor = palette.hoverBorder
		}
		renderer.SetDrawColor(sbColor.R, sbColor.G, sbColor.B, sbColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}
	if hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: hTrack.X, Y: hTrack.Y, W: hTrack.W, H: hTrack.H})
		sbColor := palette.scrollbar
		if t.draggingHScroll || t.hScrollHovered {
			sbColor = palette.hoverBorder
		}
		renderer.SetDrawColor(sbColor.R, sbColor.G, sbColor.B, sbColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: hThumb.X, Y: hThumb.Y + 1, W: hThumb.W, H: hThumb.H - 2})
	}
	// 縦横両方のバーが出ているときの右下コーナー埋め
	if vVis && hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{
			X: vTrack.X,
			Y: hTrack.Y,
			W: vTrack.W,
			H: hTrack.H,
		})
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

// selectionRange は現在の選択矩形（minRow, minCol, maxRow, maxCol）を返します。
func (t *QTableWidget) selectionRange() (r1, c1, r2, c2 int, ok bool) {
	if t.currentRow < 0 || t.currentCol < 0 || t.rows == 0 || t.cols == 0 {
		return 0, 0, 0, 0, false
	}
	ar, ac := t.selAnchorRow, t.selAnchorCol
	if ar < 0 || ac < 0 {
		return t.currentRow, t.currentCol, t.currentRow, t.currentCol, true
	}
	r1, r2 = min(ar, t.currentRow), max(ar, t.currentRow)
	c1, c2 = min(ac, t.currentCol), max(ac, t.currentCol)
	return r1, c1, r2, c2, true
}

func (t *QTableWidget) isCellSelected(r, c int) bool {
	r1, c1, r2, c2, ok := t.selectionRange()
	if !ok {
		return false
	}
	return r >= r1 && r <= r2 && c >= c1 && c <= c2
}

// copySelectionToClipboard は選択範囲のセルをタブ区切り（TSV）形式でクリップボードへコピーします。
func (t *QTableWidget) copySelectionToClipboard() {
	r1, c1, r2, c2, ok := t.selectionRange()
	if !ok {
		return
	}
	var lines []string
	for r := r1; r <= r2; r++ {
		cols := make([]string, 0, c2-c1+1)
		for c := c1; c <= c2; c++ {
			val := ""
			if item := t.items[r][c]; item != nil {
				val = item.Text
			}
			cols = append(cols, val)
		}
		lines = append(lines, strings.Join(cols, "\t"))
	}
	sdl.SetClipboardText(strings.Join(lines, "\n"))
}

// clearSelectionCells は選択範囲内の編集可能なセルのテキストを空にします。
func (t *QTableWidget) clearSelectionCells() {
	if !t.editable {
		return
	}
	r1, c1, r2, c2, ok := t.selectionRange()
	if !ok {
		return
	}
	for r := r1; r <= r2; r++ {
		for c := c1; c <= c2; c++ {
			item := t.items[r][c]
			if item != nil && item.Editable && item.Text != "" {
				item.Text = ""
				t.CellChanged.Emit(QTableCell{Row: r, Col: c})
			}
		}
	}
}

// pasteFromClipboard はクリップボードのテキスト（TSV / 改行区切り）を選択起点セルから貼り付けます。
func (t *QTableWidget) pasteFromClipboard() {
	if !t.editable || t.rows == 0 || t.cols == 0 {
		return
	}
	clip, err := sdl.GetClipboardText()
	if err != nil || clip == "" {
		return
	}
	startR, startC, _, _, ok := t.selectionRange()
	if !ok {
		startR, startC = 0, 0
	}

	normalized := strings.ReplaceAll(clip, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")

	rowLines := strings.Split(normalized, "\n")
	endR, endC := startR, startC

	for dr, line := range rowLines {
		r := startR + dr
		if r >= t.rows {
			break
		}
		cells := strings.Split(line, "\t")
		for dc, val := range cells {
			c := startC + dc
			if c >= t.cols {
				break
			}
			item := t.items[r][c]
			if item != nil && !item.Editable {
				continue
			}
			if item == nil {
				t.items[r][c] = NewQTableWidgetItem(val)
			} else {
				item.Text = val
			}
			t.CellChanged.Emit(QTableCell{Row: r, Col: c})
			if r > endR {
				endR = r
			}
			if c > endC {
				endC = c
			}
		}
	}

	// 貼り付けた範囲全体を選択状態にする
	t.selAnchorRow = startR
	t.selAnchorCol = startC
	t.currentRow = endR
	t.currentCol = endC
	t.ensureCellVisible(endR, endC)
}
