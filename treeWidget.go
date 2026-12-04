package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

// QTreeWidgetItem は複数列のデータを保持できるツリーノードです。
type QTreeWidgetItem struct {
	texts      []string
	alignments []QAlignment
	Enabled    bool
	Expanded   bool
	Checkable  bool
	Checked    bool

	parent   *QTreeWidgetItem
	children []*QTreeWidgetItem

	hasTextColor bool
	textColor    sdl.Color
}

// NewQTreeWidgetItem は1つ以上の列テキストを指定してノードを生成します。
func NewQTreeWidgetItem(texts ...string) *QTreeWidgetItem {
	tCopy := append([]string(nil), texts...)
	if len(tCopy) == 0 {
		tCopy = []string{""}
	}
	return &QTreeWidgetItem{
		texts:   tCopy,
		Enabled: true,
	}
}

func (it *QTreeWidgetItem) SetText(col int, text string) {
	if col < 0 {
		return
	}
	for len(it.texts) <= col {
		it.texts = append(it.texts, "")
	}
	it.texts[col] = text
}

func (it *QTreeWidgetItem) Text(col int) string {
	if col < 0 || col >= len(it.texts) {
		return ""
	}
	return it.texts[col]
}

func (it *QTreeWidgetItem) SetTextAlignment(col int, align QAlignment) {
	if col < 0 {
		return
	}
	for len(it.alignments) <= col {
		it.alignments = append(it.alignments, AlignLeft|AlignVCenter)
	}
	it.alignments[col] = align
}

func (it *QTreeWidgetItem) textAlignment(col int) QAlignment {
	if col < 0 || col >= len(it.alignments) || it.alignments[col] == 0 {
		return AlignLeft | AlignVCenter
	}
	return it.alignments[col]
}

func (it *QTreeWidgetItem) SetEnabled(enabled bool)   { it.Enabled = enabled }
func (it *QTreeWidgetItem) SetExpanded(expanded bool) { it.Expanded = expanded }
func (it *QTreeWidgetItem) IsExpanded() bool          { return it.Expanded }
func (it *QTreeWidgetItem) Parent() *QTreeWidgetItem  { return it.parent }
func (it *QTreeWidgetItem) ChildCount() int           { return len(it.children) }

func (it *QTreeWidgetItem) Child(index int) *QTreeWidgetItem {
	if index < 0 || index >= len(it.children) {
		return nil
	}
	return it.children[index]
}

func (it *QTreeWidgetItem) AddChild(child *QTreeWidgetItem) {
	if child == nil {
		return
	}
	child.parent = it
	it.children = append(it.children, child)
}

func (it *QTreeWidgetItem) SetCheckable(checkable bool) {
	it.Checkable = checkable
	if !checkable {
		it.Checked = false
	}
}

func (it *QTreeWidgetItem) SetChecked(checked bool) { it.Checked = checked }
func (it *QTreeWidgetItem) IsChecked() bool         { return it.Checkable && it.Checked }

func (it *QTreeWidgetItem) SetTextColor(r, g, b, a uint8) {
	it.textColor = sdl.Color{R: r, G: g, B: b, A: a}
	it.hasTextColor = true
}

type visibleTreeRow struct {
	item        *QTreeWidgetItem
	depth       int
	isLastChild bool
	ancestors   []bool
}

// QTreeWidget は Qt6 Fusion スタイルの複数列ツリーウィジェットです。
type QTreeWidget struct {
	QBaseWidget
	cols            int
	headerLabels    []string
	colWidths       []float32
	defaultColWidth float32
	headerHidden    bool
	headerHeight    float32
	showBranchLines bool

	topItems        []*QTreeWidgetItem
	currentItem     *QTreeWidgetItem
	hoveredRow      int
	focused         bool
	rowHeight       float32
	indentWidth     float32
	alternatingRows bool

	scrollY          float32
	draggingScroll   bool
	scrollDragStartY float32
	scrollStartVal   float32
	scrollHovered    bool

	// 列幅リサイズ状態
	hoveredColDivider  int
	resizingCol        int
	resizeStartX       float32
	resizeStartWidth   float32
	cursorEW           *sdl.Cursor
	cursorDefault      *sdl.Cursor
	resizeCursorActive bool

	lastClickTicks uint64
	lastClickItem  *QTreeWidgetItem

	CurrentItemChanged QSignal[*QTreeWidgetItem]
	ItemClicked        QSignal[*QTreeWidgetItem]
	ItemDoubleClicked  QSignal[*QTreeWidgetItem]
	ItemExpanded       QSignal[*QTreeWidgetItem]
	ItemCollapsed      QSignal[*QTreeWidgetItem]
	ItemChanged        QSignal[*QTreeWidgetItem]
}

func NewQTreeWidget() *QTreeWidget {
	cEW, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_EW_RESIZE)
	cDef, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_DEFAULT)

	tw := &QTreeWidget{
		defaultColWidth:   160,
		headerHeight:      28,
		showBranchLines:   true,
		hoveredRow:        -1,
		rowHeight:         26,
		indentWidth:       20,
		hoveredColDivider: -1,
		resizingCol:       -1,
		cursorEW:          cEW,
		cursorDefault:     cDef,
	}
	tw.SetColumnCount(1)
	tw.SetHeaderLabels([]string{"アイテム"})
	return tw
}

func (t *QTreeWidget) ColumnCount() int { return t.cols }

func (t *QTreeWidget) SetColumnCount(cols int) {
	if cols < 1 {
		cols = 1
	}
	newLabels := make([]string, cols)
	newWidths := make([]float32, cols)
	for c := 0; c < cols; c++ {
		if c < t.cols {
			newLabels[c] = t.headerLabels[c]
			newWidths[c] = t.colWidths[c]
		} else {
			newWidths[c] = t.defaultColWidth
		}
	}
	t.cols = cols
	t.headerLabels = newLabels
	t.colWidths = newWidths
}

func (t *QTreeWidget) SetHeaderLabels(labels []string) {
	if len(labels) > t.cols {
		t.SetColumnCount(len(labels))
	}
	for i := 0; i < t.cols && i < len(labels); i++ {
		t.headerLabels[i] = labels[i]
	}
}

func (t *QTreeWidget) SetHeaderLabel(label string) {
	t.SetHeaderLabels([]string{label})
}

func (t *QTreeWidget) SetColumnWidth(col int, width float32) {
	if col >= 0 && col < t.cols && width >= 24 {
		t.colWidths[col] = width
	}
}

func (t *QTreeWidget) SetHeaderHidden(hidden bool)         { t.headerHidden = hidden }
func (t *QTreeWidget) SetBranchLinesVisible(show bool)     { t.showBranchLines = show }
func (t *QTreeWidget) SetAlternatingRowColors(enable bool) { t.alternatingRows = enable }
func (t *QTreeWidget) CurrentItem() *QTreeWidgetItem       { return t.currentItem }
func (t *QTreeWidget) TopLevelItemCount() int              { return len(t.topItems) }

func (t *QTreeWidget) SetIndentation(indent float32) {
	if indent >= 10 {
		t.indentWidth = indent
	}
}

func (t *QTreeWidget) AddTopLevelItem(item *QTreeWidgetItem) {
	if item == nil {
		return
	}
	item.parent = nil
	t.topItems = append(t.topItems, item)
}

func (t *QTreeWidget) TopLevelItem(index int) *QTreeWidgetItem {
	if index < 0 || index >= len(t.topItems) {
		return nil
	}
	return t.topItems[index]
}

func (t *QTreeWidget) ExpandAll() {
	var walk func(items []*QTreeWidgetItem)
	walk = func(items []*QTreeWidgetItem) {
		for _, it := range items {
			if len(it.children) > 0 {
				it.Expanded = true
				walk(it.children)
			}
		}
	}
	walk(t.topItems)
}

func (t *QTreeWidget) CollapseAll() {
	var walk func(items []*QTreeWidgetItem)
	walk = func(items []*QTreeWidgetItem) {
		for _, it := range items {
			it.Expanded = false
			walk(it.children)
		}
	}
	walk(t.topItems)
	t.scrollY = 0
}

func (t *QTreeWidget) Clear() {
	prev := t.currentItem
	t.topItems = nil
	t.currentItem = nil
	t.hoveredRow = -1
	t.scrollY = 0
	if prev != nil {
		t.CurrentItemChanged.Emit(nil)
	}
}

func (t *QTreeWidget) SetCurrentItem(item *QTreeWidgetItem) {
	if item != nil && !item.Enabled {
		return
	}
	if t.currentItem == item {
		return
	}
	t.currentItem = item
	if item != nil {
		t.ensureItemVisible(item)
	}
	t.CurrentItemChanged.Emit(item)
}

func (t *QTreeWidget) toggleItemExpanded(item *QTreeWidgetItem) {
	if item == nil || len(item.children) == 0 {
		return
	}
	item.Expanded = !item.Expanded
	if item.Expanded {
		t.ItemExpanded.Emit(item)
	} else {
		t.ItemCollapsed.Emit(item)
	}
}

func (t *QTreeWidget) flattenVisible() []visibleTreeRow {
	var rows []visibleTreeRow
	var walk func(items []*QTreeWidgetItem, depth int, ancestors []bool)
	walk = func(items []*QTreeWidgetItem, depth int, ancestors []bool) {
		for i, it := range items {
			isLast := i == len(items)-1
			ancCopy := append([]bool(nil), ancestors...)
			rows = append(rows, visibleTreeRow{
				item:        it,
				depth:       depth,
				isLastChild: isLast,
				ancestors:   ancCopy,
			})
			if it.Expanded && len(it.children) > 0 {
				walk(it.children, depth+1, append(ancCopy, !isLast))
			}
		}
	}
	walk(t.topItems, 0, nil)
	return rows
}

func (t *QTreeWidget) currentHeaderHeight() float32 {
	if t.headerHidden {
		return 0
	}
	return t.headerHeight
}

// resolvedColumnWidths は各列の実際の描画幅を返します（最終列は残り幅いっぱいに広げる）
func (t *QTreeWidget) resolvedColumnWidths(innerW float32) []float32 {
	widths := make([]float32, t.cols)
	var sumPrev float32
	for c := 0; c < t.cols-1; c++ {
		widths[c] = t.colWidths[c]
		sumPrev += widths[c]
	}
	lastW := t.colWidths[t.cols-1]
	if remain := innerW - sumPrev; remain > lastW {
		lastW = remain
	}
	widths[t.cols-1] = max(lastW, 0)
	return widths
}

func (t *QTreeWidget) headerColDividerAt(px, py float32) int {
	if t.headerHidden || t.cols <= 1 {
		return -1
	}
	bounds := t.GetBounds()
	headH := t.currentHeaderHeight()
	if py < bounds.Y || py > bounds.Y+headH {
		return -1
	}
	const hitHalfW float32 = 4.0
	curX := bounds.X + 1
	// 最終列の右端はリサイズ対象外とする
	for c := 0; c < t.cols-1; c++ {
		divX := curX + t.colWidths[c]
		if px >= divX-hitHalfW && px <= divX+hitHalfW {
			return c
		}
		curX = divX
	}
	return -1
}

func (t *QTreeWidget) updateResizeCursor(active bool) {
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

func (t *QTreeWidget) scrollMetrics(rowCount int) (visible bool, trackRect, thumbRect QRect, maxScrollY float32) {
	bounds := t.GetBounds()
	headH := t.currentHeaderHeight()
	const sbW float32 = 10
	viewH := max(bounds.H-headH-2, 0)
	totalH := float32(rowCount) * t.rowHeight
	if totalH <= viewH || viewH <= 0 {
		return false, QRect{}, QRect{}, 0
	}

	maxScrollY = totalH - viewH
	trackRect = QRect{
		X: bounds.X + bounds.W - sbW - 1,
		Y: bounds.Y + headH + 1,
		W: sbW,
		H: viewH,
	}
	thumbH := clampFloat32(trackRect.H*(viewH/totalH), 24, trackRect.H)
	ratio := clampFloat32(t.scrollY/maxScrollY, 0, 1)
	thumbRect = QRect{
		X: trackRect.X,
		Y: trackRect.Y + (trackRect.H-thumbH)*ratio,
		W: trackRect.W,
		H: thumbH,
	}
	return true, trackRect, thumbRect, maxScrollY
}

func (t *QTreeWidget) ensureItemVisible(target *QTreeWidgetItem) {
	rows := t.flattenVisible()
	rowIdx := -1
	for i, r := range rows {
		if r.item == target {
			rowIdx = i
			break
		}
	}
	if rowIdx < 0 {
		return
	}
	bounds := t.GetBounds()
	headH := t.currentHeaderHeight()
	viewH := max(bounds.H-headH-2, 0)
	if viewH <= 0 {
		return
	}
	rowTop := float32(rowIdx) * t.rowHeight
	rowBottom := rowTop + t.rowHeight
	if rowTop < t.scrollY {
		t.scrollY = rowTop
	} else if rowBottom > t.scrollY+viewH {
		t.scrollY = rowBottom - viewH
	}
	totalH := float32(len(rows)) * t.rowHeight
	t.scrollY = clampFloat32(t.scrollY, 0, max(totalH-viewH, 0))
}

func (t *QTreeWidget) rowMetrics(row, depth int) (arrowHit, checkDraw, checkHit QRect, textStartX float32) {
	bounds := t.GetBounds()
	headH := t.currentHeaderHeight()
	rowTop := bounds.Y + headH + 1 - t.scrollY + float32(row)*t.rowHeight
	baseX := bounds.X + 6 + float32(depth)*t.indentWidth

	const arrowAreaW float32 = 18
	arrowHit = QRect{X: baseX, Y: rowTop, W: arrowAreaW, H: t.rowHeight}
	curX := baseX + arrowAreaW

	const boxSize float32 = 15
	checkDraw = QRect{
		X: curX + 2,
		Y: rowTop + (t.rowHeight-boxSize)/2,
		W: boxSize,
		H: boxSize,
	}
	checkHit = QRect{
		X: curX,
		Y: rowTop,
		W: boxSize + 6,
		H: t.rowHeight,
	}
	textStartX = curX + 4
	return arrowHit, checkDraw, checkHit, textStartX
}

func (t *QTreeWidget) rowAt(px, py float32, rows []visibleTreeRow) int {
	bounds := t.GetBounds()
	headH := t.currentHeaderHeight()
	sbVis, _, _, _ := t.scrollMetrics(len(rows))
	rightMargin := float32(1)
	if sbVis {
		rightMargin = 12
	}
	inner := QRect{
		X: bounds.X + 1,
		Y: bounds.Y + headH + 1,
		W: max(bounds.W-1-rightMargin, 0),
		H: max(bounds.H-headH-2, 0),
	}
	if !inner.Contains(px, py) || t.rowHeight <= 0 {
		return -1
	}
	row := int(((py - inner.Y) + t.scrollY) / t.rowHeight)
	if row < 0 || row >= len(rows) {
		return -1
	}
	return row
}

func (t *QTreeWidget) HandleEvent(event *sdl.Event) bool {
	bounds := t.GetBounds()
	rows := t.flattenVisible()
	sbVis, sbTrack, sbThumb, sbMaxY := t.scrollMetrics(len(rows))

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()

		if t.resizingCol >= 0 && t.resizingCol < t.cols-1 {
			delta := me.X - t.resizeStartX
			t.colWidths[t.resizingCol] = max(t.resizeStartWidth+delta, 36.0)
			return true
		}

		t.hoveredColDivider = t.headerColDividerAt(me.X, me.Y)
		t.updateResizeCursor(t.hoveredColDivider >= 0)

		t.scrollHovered = sbVis && sbTrack.Contains(me.X, me.Y)

		if t.draggingScroll && sbVis {
			if movable := sbTrack.H - sbThumb.H; movable > 0 {
				delta := me.Y - t.scrollDragStartY
				t.scrollY = clampFloat32(t.scrollStartVal+(delta/movable)*sbMaxY, 0, sbMaxY)
			}
			return true
		}
		t.hoveredRow = t.rowAt(me.X, me.Y, rows)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if divCol := t.headerColDividerAt(be.X, be.Y); divCol >= 0 {
			t.focused = true
			t.resizingCol = divCol
			t.resizeStartX = be.X
			t.resizeStartWidth = t.colWidths[divCol]
			t.updateResizeCursor(true)
			return true
		}

		if sbVis && sbTrack.Contains(be.X, be.Y) {
			t.focused = true
			if sbThumb.Contains(be.X, be.Y) {
				t.draggingScroll = true
				t.scrollDragStartY = be.Y
				t.scrollStartVal = t.scrollY
			} else if movable := sbTrack.H - sbThumb.H; movable > 0 {
				ratio := clampFloat32((be.Y-sbThumb.H/2-sbTrack.Y)/movable, 0, 1)
				t.scrollY = ratio * sbMaxY
				t.draggingScroll = true
				t.scrollDragStartY = be.Y
				t.scrollStartVal = t.scrollY
			}
			return true
		}

		if bounds.Contains(be.X, be.Y) {
			t.focused = true
			rowIdx := t.rowAt(be.X, be.Y, rows)
			if rowIdx >= 0 {
				entry := rows[rowIdx]
				item := entry.item
				if !item.Enabled {
					return true
				}

				arrowHit, _, checkHit, _ := t.rowMetrics(rowIdx, entry.depth)

				if len(item.children) > 0 && arrowHit.Contains(be.X, be.Y) {
					t.toggleItemExpanded(item)
					t.lastClickTicks = 0
					return true
				}

				t.SetCurrentItem(item)

				if item.Checkable && checkHit.Contains(be.X, be.Y) {
					item.Checked = !item.Checked
					t.ItemClicked.Emit(item)
					t.ItemChanged.Emit(item)
					t.lastClickTicks = 0
					return true
				}

				t.ItemClicked.Emit(item)

				now := sdl.Ticks()
				if item == t.lastClickItem && now-t.lastClickTicks <= 400 {
					t.ItemDoubleClicked.Emit(item)
					t.toggleItemExpanded(item)
					t.lastClickTicks = 0
				} else {
					t.lastClickTicks = now
					t.lastClickItem = item
				}
			}
			return true
		}
		t.focused = false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			if t.resizingCol >= 0 {
				t.resizingCol = -1
				t.updateResizeCursor(t.hoveredColDivider >= 0)
				return true
			}
			if t.draggingScroll {
				t.draggingScroll = false
				return true
			}
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || t.focused {
			t.scrollY = clampFloat32(t.scrollY-we.Y*t.rowHeight*2, 0, sbMaxY)
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !t.focused || len(rows) == 0 {
			return false
		}
		ke := event.KeyboardEvent()
		curIdx := -1
		for i, r := range rows {
			if r.item == t.currentItem {
				curIdx = i
				break
			}
		}

		switch ke.Key {
		case sdl.K_UP:
			t.moveSelection(rows, curIdx, -1)
			return true
		case sdl.K_DOWN:
			t.moveSelection(rows, curIdx, 1)
			return true
		case sdl.K_RIGHT:
			if t.currentItem != nil && len(t.currentItem.children) > 0 {
				if !t.currentItem.Expanded {
					t.toggleItemExpanded(t.currentItem)
				} else if t.currentItem.children[0].Enabled {
					t.SetCurrentItem(t.currentItem.children[0])
				}
			}
			return true
		case sdl.K_LEFT:
			if t.currentItem != nil {
				if t.currentItem.Expanded && len(t.currentItem.children) > 0 {
					t.toggleItemExpanded(t.currentItem)
				} else if t.currentItem.parent != nil && t.currentItem.parent.Enabled {
					t.SetCurrentItem(t.currentItem.parent)
				}
			}
			return true
		case sdl.K_SPACE:
			if t.currentItem != nil && t.currentItem.Enabled && t.currentItem.Checkable {
				t.currentItem.Checked = !t.currentItem.Checked
				t.ItemChanged.Emit(t.currentItem)
				return true
			}
		}
	}
	return false
}

func (t *QTreeWidget) moveSelection(rows []visibleTreeRow, curIdx, step int) {
	if len(rows) == 0 {
		return
	}
	idx := curIdx
	if idx < 0 {
		if step > 0 {
			idx = -1
		} else {
			idx = len(rows)
		}
	}
	for {
		idx += step
		if idx < 0 || idx >= len(rows) {
			return
		}
		if rows[idx].item.Enabled {
			t.SetCurrentItem(rows[idx].item)
			return
		}
	}
}

func (t *QTreeWidget) Draw(renderer *sdl.Renderer) {
	bounds := t.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	font := t.ResolveFont()
	headH := t.currentHeaderHeight()

	// 1. 全体ベース背景
	bg := palette.surface
	if t.hasBackgroundColor {
		bg = t.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	rows := t.flattenVisible()
	sbVis, sbTrack, sbThumb, _ := t.scrollMetrics(len(rows))
	rightMargin := float32(1)
	if sbVis {
		rightMargin = 12
	}
	innerX := bounds.X + 1
	innerY := bounds.Y + headH + 1
	innerW := max(bounds.W-1-rightMargin, 0)
	innerH := max(bounds.H-headH-2, 0)
	colWidths := t.resolvedColumnWidths(innerW)

	// 2. マルチカラムヘッダーバーの描画
	if !t.headerHidden && headH > 0 {
		hRect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: headH}
		renderer.SetDrawColor(palette.button.R, palette.button.G, palette.button.B, palette.button.A)
		renderer.RenderFillRect(hRect)

		hl := palette.buttonHighlight
		renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
		renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+bounds.W-2, bounds.Y+1)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(bounds.X, bounds.Y+headH-1, bounds.X+bounds.W, bounds.Y+headH-1)
		colX := innerX
		for c := 0; c < t.cols; c++ {
			cw := colWidths[c]
			if cw <= 0 {
				break
			}
			// 列間の区切り線
			if c > 0 {
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
				renderer.RenderLine(colX, bounds.Y+3, colX, bounds.Y+headH-4)
			}
			if font != nil && c < len(t.headerLabels) && t.headerLabels[c] != "" {
				title := ElideTextTTF(font, t.headerLabels[c], max(cw-16, 0))
				_, th := MeasureText(font, title)
				RenderText(renderer, font, title, colX+8, bounds.Y+(headH-th)/2, palette.text)
			}
			colX += cw
		}
	}
	// 3. ツリー本体ビューポート
	if font != nil && innerW > 0 && innerH > 0 {
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(innerX),
			Y: int32(innerY),
			W: int32(innerW),
			H: int32(innerH),
		})
		curY := innerY - t.scrollY
		for i, entry := range rows {
			if curY+t.rowHeight < innerY {
				curY += t.rowHeight
				continue
			}
			if curY > innerY+innerH {
				break
			}

			// 前の行の列クリッピングが残らないよう、行全体のクリップ領域へリセットする
			renderer.SetClipRect(&sdl.Rect{
				X: int32(innerX),
				Y: int32(innerY),
				W: int32(innerW),
				H: int32(innerH),
			})

			item := entry.item
			isSelected := item == t.currentItem
			isHovered := i == t.hoveredRow && item.Enabled
			rowRect := &sdl.FRect{X: innerX, Y: curY, W: innerW, H: t.rowHeight}
			if isSelected {
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
				renderer.RenderFillRect(rowRect)
			} else if isHovered {
				renderer.SetDrawColor(palette.buttonHover.R, palette.buttonHover.G, palette.buttonHover.B, 255)
				renderer.RenderFillRect(rowRect)
			} else if t.alternatingRows && i%2 == 1 {
				renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
				renderer.RenderFillRect(rowRect)
			}
			// 第0列（ツリー階層・矢印・チェックボックス・主テキスト）
			col0W := colWidths[0]
			if col0W > 0 {
				renderer.SetClipRect(&sdl.Rect{
					X: int32(innerX),
					Y: int32(max(curY, innerY)),
					W: int32(min(col0W, innerW)),
					H: int32(t.rowHeight),
				})
				arrowHit, checkDraw, _, textX := t.rowMetrics(i, entry.depth)
				midY := curY + t.rowHeight/2
				if t.showBranchLines && entry.depth > 0 {
					branchCol := palette.border
					if isSelected {
						branchCol = selectionTextColor()
						branchCol.A = 110
					}
					prevMode, _ := renderer.DrawBlendMode()
					renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
					renderer.SetDrawColor(branchCol.R, branchCol.G, branchCol.B, branchCol.A)
					for d := 0; d < entry.depth-1; d++ {
						if d < len(entry.ancestors) && entry.ancestors[d] {
							vx := bounds.X + 6 + float32(d)*t.indentWidth + 9
							renderer.RenderLine(vx, curY, vx, curY+t.rowHeight)
						}
					}
					parentVX := bounds.X + 6 + float32(entry.depth-1)*t.indentWidth + 9
					endY := curY + t.rowHeight
					if entry.isLastChild {
						endY = midY
					}
					renderer.RenderLine(parentVX, curY, parentVX, endY)
					renderer.RenderLine(parentVX, midY, arrowHit.X+2, midY)
					renderer.SetDrawBlendMode(prevMode)
				}
				if len(item.children) > 0 {
					arrowCol := palette.text
					if !item.Enabled {
						arrowCol = palette.disabledText
					} else if isSelected {
						arrowCol = selectionTextColor()
					}
					renderer.SetDrawColor(arrowCol.R, arrowCol.G, arrowCol.B, arrowCol.A)
					cx := arrowHit.X + arrowHit.W/2
					cy := midY
					if item.Expanded {
						renderer.RenderLine(cx-4, cy-2, cx, cy+2)
						renderer.RenderLine(cx-4, cy-1, cx, cy+3)
						renderer.RenderLine(cx, cy+2, cx+4, cy-2)
						renderer.RenderLine(cx, cy+3, cx+4, cy-1)
					} else {
						renderer.RenderLine(cx-2, cy-4, cx+2, cy)
						renderer.RenderLine(cx-1, cy-4, cx+3, cy)
						renderer.RenderLine(cx+2, cy, cx-2, cy+4)
						renderer.RenderLine(cx+3, cy, cx-1, cy+4)
					}
				}
				if item.Checkable {
					box := sdl.FRect{X: checkDraw.X, Y: checkDraw.Y, W: checkDraw.W, H: checkDraw.H}
					boxFill := palette.surface
					boxBorder := palette.buttonBorder
					if !item.Enabled {
						boxFill = palette.disabledSurface
						boxBorder = palette.border
					} else if isSelected {
						if item.Checked {
							boxFill = selectionTextColor()
							boxBorder = selectionTextColor()
						} else {
							boxFill = palette.accent
							boxBorder = selectionTextColor()
						}
					} else if item.Checked {
						boxFill = palette.accent
						boxBorder = palette.accent
					}
					drawSoftRoundedRect(renderer, box, boxFill, boxBorder)
					if item.Checked {
						chkCol := sdl.Color{R: 255, G: 255, B: 255, A: 255}
						if !item.Enabled {
							chkCol = palette.disabledText
						} else if isSelected {
							chkCol = palette.accent
						}
						renderer.SetDrawColor(chkCol.R, chkCol.G, chkCol.B, chkCol.A)
						s := checkDraw.W / 15.0
						x1, y1 := checkDraw.X+3.2*s, checkDraw.Y+7.8*s
						x2, y2 := checkDraw.X+6.4*s, checkDraw.Y+11.0*s
						x3, y3 := checkDraw.X+12.0*s, checkDraw.Y+4.5*s
						for off := float32(-0.5); off <= 0.5; off += 0.5 {
							renderer.RenderLine(x1, y1+off, x2, y2+off)
							renderer.RenderLine(x2, y2+off, x3, y3+off)
						}
					}
					textX = checkDraw.X + checkDraw.W + 7
				}
				availW := max(innerX+col0W-textX-6, 0)
				if availW > 0 && item.Text(0) != "" {
					dispText := ElideTextTTF(font, item.Text(0), availW)
					_, th := MeasureText(font, dispText)
					ty := curY + (t.rowHeight-th)/2
					tc := palette.text
					if !item.Enabled {
						tc = palette.disabledText
					} else if isSelected {
						tc = selectionTextColor()
					} else if item.hasTextColor {
						tc = item.textColor
					} else if t.hasTextColor {
						tc = t.textColor
					}
					RenderText(renderer, font, dispText, textX, ty, tc)
				}
			}
			// 第1列以降の描画
			colX := innerX + col0W
			for c := 1; c < t.cols; c++ {
				cw := colWidths[c]
				if cw <= 0 || colX >= innerX+innerW {
					break
				}
				clipW := min(cw, innerX+innerW-colX)
				renderer.SetClipRect(&sdl.Rect{
					X: int32(colX),
					Y: int32(max(curY, innerY)),
					W: int32(clipW),
					H: int32(t.rowHeight),
				})
				txt := item.Text(c)
				if txt != "" {
					const padX float32 = 8
					availW := max(cw-padX*2, 0)
					if availW > 0 {
						dispText := ElideTextTTF(font, txt, availW)
						tw, th := MeasureText(font, dispText)
						align := item.textAlignment(c)
						tx := colX + padX
						if (align & AlignHCenter) != 0 {
							tx = colX + (cw-tw)/2
						} else if (align & AlignRight) != 0 {
							tx = colX + cw - padX - tw
						}
						ty := curY + (t.rowHeight-th)/2
						tc := palette.text
						if !item.Enabled {
							tc = palette.disabledText
						} else if isSelected {
							tc = selectionTextColor()
						} else if item.hasTextColor {
							tc = item.textColor
						} else if t.hasTextColor {
							tc = t.textColor
						}
						RenderText(renderer, font, dispText, tx, ty, tc)
					}
				}
				colX += cw
			}
			curY += t.rowHeight
		}
		// 縦の薄い列区切り線を描画
		renderer.SetClipRect(&sdl.Rect{
			X: int32(innerX),
			Y: int32(innerY),
			W: int32(innerW),
			H: int32(innerH),
		})
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 70)
		divX := innerX
		for c := 0; c < t.cols-1; c++ {
			divX += colWidths[c]
			if divX < innerX+innerW {
				renderer.RenderLine(divX, innerY, divX, innerY+innerH)
			}
		}
		renderer.SetDrawBlendMode(prevMode)
		restoreClip(renderer, prevClip)
	}
	// 列幅リサイズ中のガイドライン強調
	activeDiv := t.resizingCol
	if activeDiv < 0 {
		activeDiv = t.hoveredColDivider
	}
	if activeDiv >= 0 && activeDiv < t.cols-1 {
		divX := innerX
		for c := 0; c <= activeDiv; c++ {
			divX += colWidths[c]
		}
		if divX >= innerX && divX <= innerX+innerW {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
			guideBottom := bounds.Y + headH
			if t.resizingCol >= 0 {
				guideBottom = bounds.Y + bounds.H
			}
			renderer.RenderLine(divX, bounds.Y, divX, guideBottom)
			renderer.RenderLine(divX-1, bounds.Y, divX-1, guideBottom)
		}
	}
	// 4. 縦スクロールバー
	if sbVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: sbTrack.X, Y: sbTrack.Y, W: sbTrack.W, H: sbTrack.H})
		sbColor := palette.scrollbar
		if t.draggingScroll || t.scrollHovered {
			sbColor = palette.hoverBorder
		}
		renderer.SetDrawColor(sbColor.R, sbColor.G, sbColor.B, sbColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: sbThumb.X + 1, Y: sbThumb.Y, W: sbThumb.W - 2, H: sbThumb.H})
	}
	// 5. 外枠線
	border := palette.border
	if t.focused {
		border = palette.accent
	}
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}
