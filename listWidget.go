package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

type QListWidgetItem struct {
	Text      string
	Enabled   bool
	Checkable bool
	Checked   bool
	Alignment QAlignment

	hasTextColor bool
	textColor    sdl.Color
	hasBgColor   bool
	bgColor      sdl.Color
}

func NewQListWidgetItem(text string) *QListWidgetItem {
	return &QListWidgetItem{
		Text:      text,
		Enabled:   true,
		Alignment: AlignLeft | AlignVCenter,
	}
}

func (it *QListWidgetItem) SetText(text string) { it.Text = text }

func (it *QListWidgetItem) SetTextColor(r, g, b, a uint8) {
	it.textColor = sdl.Color{R: r, G: g, B: b, A: a}
	it.hasTextColor = true
}

func (it *QListWidgetItem) SetBackgroundColor(r, g, b, a uint8) {
	it.bgColor = sdl.Color{R: r, G: g, B: b, A: a}
	it.hasBgColor = true
}

func (it *QListWidgetItem) SetCheckable(checkable bool) {
	it.Checkable = checkable
	if !checkable {
		it.Checked = false
	}
}

func (it *QListWidgetItem) SetChecked(checked bool) {
	it.Checked = checked
}

func (it *QListWidgetItem) IsChecked() bool {
	return it.Checkable && it.Checked
}

type QListWidget struct {
	QBaseWidget
	items                []*QListWidgetItem
	currentRow           int
	hoveredRow           int
	focused              bool
	rowHeight            float32
	alternatingRows      bool
	AlternatingRowColors bool
	SortingEnabled       bool

	scrollY          float32
	draggingScroll   bool
	scrollDragStartY float32
	scrollStartVal   float32
	scrollHovered    bool

	lastClickTicks uint64
	lastClickRow   int

	CurrentRowChanged  QSignal[int]
	CurrentTextChanged QSignal[string]
	ItemClicked        QSignal[*QListWidgetItem]
	ItemDoubleClicked  QSignal[*QListWidgetItem]
	ItemActivated      QSignal[*QListWidgetItem]
	ItemChanged        QSignal[*QListWidgetItem]
}

func NewQListWidget() *QListWidget {
	return &QListWidget{
		currentRow:   -1,
		hoveredRow:   -1,
		rowHeight:    28,
		lastClickRow: -1,
	}
}

func (l *QListWidget) SetAlternatingRowColors(enable bool) {
	l.AlternatingRowColors = enable
}

func (l *QListWidget) SetSortingEnabled(enable bool) {
	l.SortingEnabled = enable
	if enable {
		l.SortItems()
	}
}

func (l *QListWidget) SortItems() {
	for i := 0; i < len(l.items)-1; i++ {
		for j := i + 1; j < len(l.items); j++ {
			if l.items[i].Text > l.items[j].Text {
				l.items[i], l.items[j] = l.items[j], l.items[i]
			}
		}
	}
}

func (l *QListWidget) AddItem(text string) *QListWidgetItem {
	item := NewQListWidgetItem(text)
	l.items = append(l.items, item)
	return item
}

func (l *QListWidget) AddItemObject(item *QListWidgetItem) *QListWidgetItem {
	if item == nil {
		return nil
	}
	l.items = append(l.items, item)
	return item
}

func (l *QListWidget) AddItems(texts []string) {
	for _, t := range texts {
		l.AddItem(t)
	}
}

func (l *QListWidget) InsertItem(row int, text string) *QListWidgetItem {
	item := NewQListWidgetItem(text)
	if row < 0 {
		row = 0
	}
	if row >= len(l.items) {
		l.items = append(l.items, item)
		return item
	}
	l.items = append(l.items[:row], append([]*QListWidgetItem{item}, l.items[row:]...)...)
	if l.currentRow >= row {
		l.currentRow++
	}
	return item
}

func (l *QListWidget) Clear() {
	oldRow := l.currentRow
	l.items = nil
	l.currentRow = -1
	l.hoveredRow = -1
	l.scrollY = 0
	if oldRow != -1 {
		l.CurrentRowChanged.Emit(-1)
		l.CurrentTextChanged.Emit("")
	}
}

func (l *QListWidget) Count() int      { return len(l.items) }
func (l *QListWidget) CurrentRow() int { return l.currentRow }
func (l *QListWidget) SetRowHeight(h float32) {
	if h >= 16 {
		l.rowHeight = h
	}
}

func (l *QListWidget) Item(row int) *QListWidgetItem {
	if row < 0 || row >= len(l.items) {
		return nil
	}
	return l.items[row]
}

func (l *QListWidget) CurrentItem() *QListWidgetItem {
	return l.Item(l.currentRow)
}

func (l *QListWidget) SetCurrentRow(row int) {
	if row < -1 || row >= len(l.items) {
		return
	}
	if row >= 0 && !l.items[row].Enabled {
		return
	}
	if l.currentRow == row {
		return
	}
	l.currentRow = row
	if row >= 0 {
		l.ensureRowVisible(row)
	}
	l.CurrentRowChanged.Emit(row)
	if item := l.CurrentItem(); item != nil {
		l.CurrentTextChanged.Emit(item.Text)
	} else {
		l.CurrentTextChanged.Emit("")
	}
}

func (l *QListWidget) scrollMetrics() (visible bool, trackRect, thumbRect QRect, maxScrollY float32) {
	bounds := l.GetBounds()
	const padY float32 = 4
	const sbW float32 = 10
	viewH := max(bounds.H-padY*2, 0)
	totalH := float32(len(l.items)) * l.rowHeight
	if totalH <= viewH || viewH <= 0 {
		return false, QRect{}, QRect{}, 0
	}

	maxScrollY = totalH - viewH
	trackRect = QRect{
		X: bounds.X + bounds.W - sbW - 2,
		Y: bounds.Y + padY,
		W: sbW,
		H: viewH,
	}
	thumbH := max(trackRect.H*(viewH/totalH), 24)
	if thumbH > trackRect.H {
		thumbH = trackRect.H
	}
	ratio := clampFloat32(l.scrollY/maxScrollY, 0, 1)
	thumbRect = QRect{
		X: trackRect.X,
		Y: trackRect.Y + (trackRect.H-thumbH)*ratio,
		W: trackRect.W,
		H: thumbH,
	}
	return true, trackRect, thumbRect, maxScrollY
}

func (l *QListWidget) ensureRowVisible(row int) {
	bounds := l.GetBounds()
	const padY float32 = 4
	viewH := max(bounds.H-padY*2, 0)
	if viewH <= 0 {
		return
	}
	rowTop := float32(row) * l.rowHeight
	rowBottom := rowTop + l.rowHeight
	if rowTop < l.scrollY {
		l.scrollY = rowTop
	} else if rowBottom > l.scrollY+viewH {
		l.scrollY = rowBottom - viewH
	}
	totalH := float32(len(l.items)) * l.rowHeight
	l.scrollY = clampFloat32(l.scrollY, 0, max(totalH-viewH, 0))
}

func (l *QListWidget) rowAt(px, py float32) int {
	bounds := l.GetBounds()
	const padY float32 = 4
	sbVis, _, _, _ := l.scrollMetrics()
	rightMargin := float32(2)
	if sbVis {
		rightMargin = 14
	}
	inner := QRect{
		X: bounds.X + 2,
		Y: bounds.Y + padY,
		W: max(bounds.W-2-rightMargin, 0),
		H: max(bounds.H-padY*2, 0),
	}
	if !inner.Contains(px, py) || l.rowHeight <= 0 {
		return -1
	}
	row := int(((py - inner.Y) + l.scrollY) / l.rowHeight)
	if row < 0 || row >= len(l.items) {
		return -1
	}
	return row
}

func (l *QListWidget) HandleEvent(event *sdl.Event) bool {
	bounds := l.GetBounds()
	sbVis, sbTrack, sbThumb, sbMaxY := l.scrollMetrics()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		l.scrollHovered = sbVis && sbTrack.Contains(me.X, me.Y)

		if l.draggingScroll && sbVis {
			if movable := sbTrack.H - sbThumb.H; movable > 0 {
				delta := me.Y - l.scrollDragStartY
				l.scrollY = clampFloat32(l.scrollStartVal+(delta/movable)*sbMaxY, 0, sbMaxY)
			}
			return true
		}
		l.hoveredRow = l.rowAt(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if sbVis && sbTrack.Contains(be.X, be.Y) {
			l.focused = true
			if sbThumb.Contains(be.X, be.Y) {
				l.draggingScroll = true
				l.scrollDragStartY = be.Y
				l.scrollStartVal = l.scrollY
			} else if movable := sbTrack.H - sbThumb.H; movable > 0 {
				ratio := clampFloat32((be.Y-sbThumb.H/2-sbTrack.Y)/movable, 0, 1)
				l.scrollY = ratio * sbMaxY
				l.draggingScroll = true
				l.scrollDragStartY = be.Y
				l.scrollStartVal = l.scrollY
			}
			return true
		}

		if bounds.Contains(be.X, be.Y) {
			l.focused = true
			row := l.rowAt(be.X, be.Y)
			if row >= 0 && l.items[row].Enabled {
				l.SetCurrentRow(row)
				item := l.items[row]

				if item.Checkable {
					_, hitRect := l.itemCheckBoxRect(row)
					if hitRect.Contains(be.X, be.Y) {
						item.Checked = !item.Checked
						l.ItemClicked.Emit(item)
						l.ItemChanged.Emit(item)
						l.lastClickTicks = 0
						return true
					}
				}

				l.ItemClicked.Emit(item)

				now := sdl.Ticks()
				if row == l.lastClickRow && now-l.lastClickTicks <= 400 {
					l.ItemDoubleClicked.Emit(item)
					l.ItemActivated.Emit(item)
					l.lastClickTicks = 0
				} else {
					l.lastClickTicks = now
					l.lastClickRow = row
				}
			}
			return true
		}
		l.focused = false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && l.draggingScroll {
			l.draggingScroll = false
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || l.focused {
			l.scrollY = clampFloat32(l.scrollY-we.Y*l.rowHeight*2, 0, sbMaxY)
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !l.focused || len(l.items) == 0 {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			l.moveSelection(-1)
			return true
		case sdl.K_DOWN:
			l.moveSelection(1)
			return true
		case sdl.K_HOME:
			l.selectFirstEnabled(0, 1)
			return true
		case sdl.K_END:
			l.selectFirstEnabled(len(l.items)-1, -1)
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER:
			if item := l.CurrentItem(); item != nil && item.Enabled {
				l.ItemActivated.Emit(item)
			}
			return true
		case sdl.K_SPACE:
			if item := l.CurrentItem(); item != nil && item.Enabled && item.Checkable {
				item.Checked = !item.Checked
				l.ItemChanged.Emit(item)
				return true
			}
		}
	}
	return false
}

func (l *QListWidget) moveSelection(step int) {
	if len(l.items) == 0 {
		return
	}
	idx := l.currentRow
	if idx < 0 {
		if step > 0 {
			idx = -1
		} else {
			idx = len(l.items)
		}
	}
	for {
		idx += step
		if idx < 0 || idx >= len(l.items) {
			return
		}
		if l.items[idx].Enabled {
			l.SetCurrentRow(idx)
			return
		}
	}
}

func (l *QListWidget) selectFirstEnabled(start, step int) {
	for idx := start; idx >= 0 && idx < len(l.items); idx += step {
		if l.items[idx].Enabled {
			l.SetCurrentRow(idx)
			return
		}
	}
}

func (l *QListWidget) Draw(renderer *sdl.Renderer) {
	bounds := l.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	bg := palette.surface
	if l.hasBackgroundColor {
		bg = l.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	sbVis, sbTrack, sbThumb, _ := l.scrollMetrics()
	const padY float32 = 4
	rightMargin := float32(4)
	if sbVis {
		rightMargin = 14
	}
	innerW := max(bounds.W-4-rightMargin, 0)
	innerH := max(bounds.H-padY*2, 0)

	font := l.ResolveFont()
	if font != nil && innerW > 0 && innerH > 0 {
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(bounds.X + 2),
			Y: int32(bounds.Y + padY),
			W: int32(innerW + 2),
			H: int32(innerH),
		})

		baseX := bounds.X + 4
		curY := bounds.Y + padY - l.scrollY

		for i, item := range l.items {
			if curY+l.rowHeight < bounds.Y {
				curY += l.rowHeight
				continue
			}
			if curY > bounds.Y+bounds.H {
				break
			}

			isSelected := i == l.currentRow
			isHovered := i == l.hoveredRow && item.Enabled
			rowRect := sdl.FRect{X: baseX, Y: curY + 1, W: innerW, H: max(l.rowHeight-2, 0)}

			if item.hasBgColor {
				renderer.SetDrawColor(item.bgColor.R, item.bgColor.G, item.bgColor.B, item.bgColor.A)
				renderer.RenderFillRect(&rowRect)
			} else if l.alternatingRows && i%2 == 1 && !isSelected && !isHovered {
				renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, palette.window.A)
				renderer.RenderFillRect(&rowRect)
			}

			if isSelected {
				drawSoftRoundedRect(renderer, rowRect, palette.accent, palette.accent)
			} else if isHovered {
				drawSoftRoundedRect(renderer, rowRect, palette.menuHover, palette.accent)
			}

			const padTextX float32 = 12
			textOffsetX := padTextX

			if item.Checkable {
				cbRect, _ := l.itemCheckBoxRect(i)
				box := sdl.FRect{X: cbRect.X, Y: cbRect.Y, W: cbRect.W, H: cbRect.H}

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
				} else if isHovered {
					boxFill = palette.buttonHover
					boxBorder = palette.accent
				}

				drawSoftRoundedRect(renderer, box, boxFill, boxBorder)

				if item.Checked {
					chkColor := sdl.Color{R: 255, G: 255, B: 255, A: 255}
					if !item.Enabled {
						chkColor = palette.disabledText
					} else if isSelected {
						chkColor = palette.accent
					}
					renderer.SetDrawColor(chkColor.R, chkColor.G, chkColor.B, chkColor.A)

					s := cbRect.W / 16.0
					x1, y1 := cbRect.X+3.5*s, cbRect.Y+8.2*s
					x2, y2 := cbRect.X+6.8*s, cbRect.Y+11.5*s
					x3, y3 := cbRect.X+12.8*s, cbRect.Y+4.8*s
					for off := float32(-0.5); off <= 0.5; off += 0.5 {
						renderer.RenderLine(x1, y1+off, x2, y2+off)
						renderer.RenderLine(x2, y2+off, x3, y3+off)
					}
				}

				textOffsetX += cbRect.W + 8
			}

			availW := max(innerW-textOffsetX-padTextX, 0)
			if availW > 0 && item.Text != "" {
				dispText := ElideTextTTF(font, item.Text, availW)
				tw, th := MeasureText(font, dispText)

				tx := baseX + textOffsetX
				if (item.Alignment & AlignHCenter) != 0 {
					tx = baseX + textOffsetX + (availW-tw)/2
				} else if (item.Alignment & AlignRight) != 0 {
					tx = baseX + innerW - padTextX - tw
				}
				ty := curY + (l.rowHeight-th)/2

				tc := palette.text
				if !item.Enabled {
					tc = palette.disabledText
				} else if isSelected {
					tc = selectionTextColor()
				} else if item.hasTextColor {
					tc = item.textColor
				} else if l.hasTextColor {
					tc = l.textColor
				}
				RenderText(renderer, font, dispText, tx, ty, tc)
			}

			curY += l.rowHeight
		}
		restoreClip(renderer, prevClip)
	}

	if sbVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: sbTrack.X, Y: sbTrack.Y, W: sbTrack.W, H: sbTrack.H})

		sbColor := palette.scrollbar
		if l.draggingScroll || l.scrollHovered {
			sbColor = palette.hoverBorder
		}
		renderer.SetDrawColor(sbColor.R, sbColor.G, sbColor.B, sbColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: sbThumb.X + 1, Y: sbThumb.Y, W: sbThumb.W - 2, H: sbThumb.H})
	}

	border := palette.border
	if l.focused {
		border = palette.accent
	}
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}

func (l *QListWidget) itemCheckBoxRect(row int) (drawRect, hitRect QRect) {
	bounds := l.GetBounds()
	const padY float32 = 4
	const padLeft float32 = 12
	const boxSize float32 = 16

	rowTop := bounds.Y + padY - l.scrollY + float32(row)*l.rowHeight
	boxX := bounds.X + 4 + padLeft
	boxY := rowTop + (l.rowHeight-boxSize)/2

	drawRect = QRect{X: boxX, Y: boxY, W: boxSize, H: boxSize}
	hitRect = QRect{
		X: bounds.X + 4,
		Y: rowTop,
		W: padLeft + boxSize + 6,
		H: l.rowHeight,
	}
	return drawRect, hitRect
}

func (l *QListWidget) SizeHint() (float32, float32) { return 200, 160 }
