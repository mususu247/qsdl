package qsdl

type gridLayoutItem struct {
	widget              QWidget
	row, column         int
	rowSpan, columnSpan int
}

// QGridLayout はウィジェットを行と列のグリッドに配置します。
type QGridLayout struct {
	QBaseWidget
	items             []gridLayoutItem
	margins           QMargins
	horizontalSpacing float32
	verticalSpacing   float32
	rowStretch        map[int]int
	columnStretch     map[int]int
}

func NewQGridLayout() *QGridLayout {
	return &QGridLayout{
		margins:           QMargins{Left: 10, Top: 10, Right: 10, Bottom: 10},
		horizontalSpacing: 8,
		verticalSpacing:   8,
		rowStretch:        make(map[int]int),
		columnStretch:     make(map[int]int),
	}
}

func (l *QGridLayout) SetContentsMargins(left, top, right, bottom float32) {
	l.margins = QMargins{Left: left, Top: top, Right: right, Bottom: bottom}
	l.updateGeometry()
}

// SetSpacing は行間と列間の間隔を同時に設定します。
func (l *QGridLayout) SetSpacing(spacing float32) {
	l.SetHorizontalSpacing(spacing)
	l.SetVerticalSpacing(spacing)
}

func (l *QGridLayout) SetHorizontalSpacing(spacing float32) {
	l.horizontalSpacing = max(spacing, 0)
	l.updateGeometry()
}

func (l *QGridLayout) SetVerticalSpacing(spacing float32) {
	l.verticalSpacing = max(spacing, 0)
	l.updateGeometry()
}

// SetRowStretch は行の伸縮比率を設定します。未指定の行は比率1です。
func (l *QGridLayout) SetRowStretch(row, stretch int) {
	if row < 0 {
		panic("row must not be negative")
	}
	l.rowStretch[row] = max(stretch, 0)
	l.updateGeometry()
}

// SetColumnStretch は列の伸縮比率を設定します。未指定の列は比率1です。
func (l *QGridLayout) SetColumnStretch(column, stretch int) {
	if column < 0 {
		panic("column must not be negative")
	}
	l.columnStretch[column] = max(stretch, 0)
	l.updateGeometry()
}

func (l *QGridLayout) AddWidget(widget QWidget, row, column int) {
	l.AddWidgetWithSpan(widget, row, column, 1, 1)
}

// AddWidgetWithSpan は指定したセルと行・列の結合範囲にウィジェットを追加します。
func (l *QGridLayout) AddWidgetWithSpan(widget QWidget, row, column, rowSpan, columnSpan int) {
	if widget == nil {
		panic("widget must not be nil")
	}
	if row < 0 || column < 0 {
		panic("row and column must not be negative")
	}
	if rowSpan <= 0 || columnSpan <= 0 {
		panic("rowSpan and columnSpan must be positive")
	}

	l.items = append(l.items, gridLayoutItem{
		widget:     widget,
		row:        row,
		column:     column,
		rowSpan:    rowSpan,
		columnSpan: columnSpan,
	})
	l.AddChild(widget)
	l.updateGeometry()
}

func (l *QGridLayout) SetBounds(r QRect) {
	l.QBaseWidget.SetBounds(r)
	l.updateGeometry()
}

func (l *QGridLayout) updateGeometry() {
	if len(l.items) == 0 {
		return
	}

	rowCount, columnCount := 0, 0
	for _, item := range l.items {
		rowCount = max(rowCount, item.row+item.rowSpan)
		columnCount = max(columnCount, item.column+item.columnSpan)
	}

	bounds := l.GetBounds()
	availableWidth := max(bounds.W-l.margins.Left-l.margins.Right-float32(columnCount-1)*l.horizontalSpacing, 0)
	availableHeight := max(bounds.H-l.margins.Top-l.margins.Bottom-float32(rowCount-1)*l.verticalSpacing, 0)
	columnWidths := distributeGridSpace(availableWidth, columnCount, l.columnStretch)
	rowHeights := distributeGridSpace(availableHeight, rowCount, l.rowStretch)

	columnPositions := make([]float32, columnCount)
	rowPositions := make([]float32, rowCount)
	x := bounds.X + l.margins.Left
	for column, width := range columnWidths {
		columnPositions[column] = x
		x += width + l.horizontalSpacing
	}
	y := bounds.Y + l.margins.Top
	for row, height := range rowHeights {
		rowPositions[row] = y
		y += height + l.verticalSpacing
	}

	for _, item := range l.items {
		width := float32(item.columnSpan-1) * l.horizontalSpacing
		for column := item.column; column < item.column+item.columnSpan; column++ {
			width += columnWidths[column]
		}
		height := float32(item.rowSpan-1) * l.verticalSpacing
		for row := item.row; row < item.row+item.rowSpan; row++ {
			height += rowHeights[row]
		}
		item.widget.SetBounds(QRect{
			X: columnPositions[item.column],
			Y: rowPositions[item.row],
			W: width,
			H: height,
		})
	}
}

func distributeGridSpace(available float32, count int, stretch map[int]int) []float32 {
	sizes := make([]float32, count)
	if count == 0 {
		return sizes
	}

	totalStretch := 0
	for index := 0; index < count; index++ {
		factor, specified := stretch[index]
		if !specified {
			factor = 1
		}
		totalStretch += factor
	}
	if totalStretch == 0 {
		for index := range sizes {
			sizes[index] = available / float32(count)
		}
		return sizes
	}

	for index := range sizes {
		factor, specified := stretch[index]
		if !specified {
			factor = 1
		}
		sizes[index] = available * float32(factor) / float32(totalStretch)
	}
	return sizes
}
