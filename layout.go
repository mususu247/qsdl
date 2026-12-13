package qsdl

type QMargins struct {
	Left, Top, Right, Bottom float32
}

type QLayoutDirection int

const (
	QDirectionVertical QLayoutDirection = iota
	QDirectionHorizontal
)

type layoutItem struct {
	widget    QWidget
	stretch   int
	fixedSize float32
	isFixed   bool
}

type sizePolicyProvider interface {
	SizePolicy() (QWidgetSizePolicy, bool)
}

type sizeHintProvider interface {
	SizeHint() (float32, float32)
}

type QBoxLayout struct {
	QBaseWidget
	direction QLayoutDirection
	items     []layoutItem
	margins   QMargins
	spacing   float32
}

func NewQVBoxLayout() *QBoxLayout {
	return &QBoxLayout{
		direction: QDirectionVertical,
		margins:   QMargins{Left: 10, Top: 10, Right: 10, Bottom: 10},
		spacing:   8,
	}
}

func NewQHBoxLayout() *QBoxLayout {
	return &QBoxLayout{
		direction: QDirectionHorizontal,
		margins:   QMargins{Left: 10, Top: 10, Right: 10, Bottom: 10},
		spacing:   8,
	}
}

func (l *QBoxLayout) SetContentsMargins(left, top, right, bottom float32) {
	l.margins = QMargins{Left: left, Top: top, Right: right, Bottom: bottom}
	l.updateGeometry()
}

func (l *QBoxLayout) SetSpacing(spacing float32) {
	l.spacing = spacing
	l.updateGeometry()
}

func (l *QBoxLayout) AddWidget(w QWidget) {
	l.AddWidgetWithStretch(w, 1)
}

func (l *QBoxLayout) AddWidgetWithStretch(w QWidget, stretch int) {
	if stretch < 0 {
		stretch = 0
	}
	l.items = append(l.items, layoutItem{widget: w, stretch: stretch})
	l.AddChild(w)
	l.updateGeometry()
}

func (l *QBoxLayout) AddLayout(subLayout *QBoxLayout) {
	l.AddWidgetWithStretch(subLayout, 1)
}

func (l *QBoxLayout) AddLayoutWithStretch(subLayout *QBoxLayout, stretch int) {
	l.AddWidgetWithStretch(subLayout, stretch)
}

func (l *QBoxLayout) AddSpacerItem(spacer *QSpacerItem) {
	if spacer == nil {
		return
	}
	var item layoutItem
	item.widget = spacer

	if l.direction == QDirectionVertical {
		if spacer.vPolicy == QSizePolicyFixed {
			item.isFixed = true
			item.fixedSize = spacer.height
			item.stretch = 0
		} else {
			item.stretch = 1
		}
	} else {
		if spacer.hPolicy == QSizePolicyFixed {
			item.isFixed = true
			item.fixedSize = spacer.width
			item.stretch = 0
		} else {
			item.stretch = 1
		}
	}

	l.items = append(l.items, item)
	l.AddChild(spacer)
	l.updateGeometry()
}

func (l *QBoxLayout) AddStretch(stretch int) {
	if stretch <= 0 {
		stretch = 1
	}
	spacer := NewQSpacerItem(0, 0, QSizePolicyExpanding, QSizePolicyExpanding)
	l.items = append(l.items, layoutItem{
		widget:  spacer,
		stretch: stretch,
	})
	l.AddChild(spacer)
	l.updateGeometry()
}

func (l *QBoxLayout) AddSpacing(size float32) {
	if size < 0 {
		size = 0
	}
	spacer := NewQSpacerItem(size, size, QSizePolicyFixed, QSizePolicyFixed)
	l.AddSpacerItem(spacer)
}

func (l *QBoxLayout) SetBounds(r QRect) {
	l.QBaseWidget.SetBounds(r)
	l.updateGeometry()
}

type fixedSizeProvider interface {
	FixedWidth() float32
	FixedHeight() float32
}

func (l *QBoxLayout) updateGeometry() {
	count := len(l.items)
	if count == 0 {
		return
	}

	b := l.GetBounds()

	availX := b.X + l.margins.Left
	availY := b.Y + l.margins.Top
	availW := b.W - (l.margins.Left + l.margins.Right)
	availH := b.H - (l.margins.Top + l.margins.Bottom)

	if availW < 0 {
		availW = 0
	}
	if availH < 0 {
		availH = 0
	}

	totalSpacing := l.spacing * float32(count-1)

	resolveItemFixed := func(item layoutItem) (bool, float32) {
		if item.isFixed {
			return true, item.fixedSize
		}
		if fp, ok := item.widget.(fixedSizeProvider); ok {
			if l.direction == QDirectionVertical && fp.FixedHeight() > 0 {
				return true, fp.FixedHeight()
			}
			if l.direction == QDirectionHorizontal && fp.FixedWidth() > 0 {
				return true, fp.FixedWidth()
			}
		}
		if sp, ok := item.widget.(sizePolicyProvider); ok {
			if pol, has := sp.SizePolicy(); has {
				hintW, hintH := float32(120), float32(32)
				if hp, ok := item.widget.(sizeHintProvider); ok {
					hintW, hintH = hp.SizeHint()
				}
				if l.direction == QDirectionVertical && (pol.Vertical == QSizePolicyFixed || pol.Vertical == QSizePolicyMaximum) {
					return true, hintH
				}
				if l.direction == QDirectionHorizontal && (pol.Horizontal == QSizePolicyFixed || pol.Horizontal == QSizePolicyMaximum) {
					return true, hintW
				}
			}
		}
		return false, 0
	}

	var fixedTotal float32
	totalStretch := 0
	for _, item := range l.items {
		if isFix, sz := resolveItemFixed(item); isFix {
			fixedTotal += sz
		} else {
			s := item.stretch
			if s == 0 {
				s = 1
			}
			totalStretch += s
		}
	}

	if l.direction == QDirectionVertical {
		flexibleH := availH - totalSpacing - fixedTotal
		if flexibleH < 0 {
			flexibleH = 0
		}
		currentY := availY

		for _, item := range l.items {
			var itemH float32
			if isFix, sz := resolveItemFixed(item); isFix {
				itemH = sz
			} else if totalStretch > 0 {
				s := item.stretch
				if s == 0 {
					s = 1
				}
				itemH = flexibleH * (float32(s) / float32(totalStretch))
			}

			itemW := availW
			if fp, ok := item.widget.(fixedSizeProvider); ok && fp.FixedWidth() > 0 {
				itemW = min(fp.FixedWidth(), availW)
			}

			item.widget.SetBounds(QRect{
				X: availX,
				Y: currentY,
				W: itemW,
				H: itemH,
			})
			currentY += itemH + l.spacing
		}
	} else {
		flexibleW := availW - totalSpacing - fixedTotal
		if flexibleW < 0 {
			flexibleW = 0
		}
		currentX := availX

		for _, item := range l.items {
			var itemW float32
			if isFix, sz := resolveItemFixed(item); isFix {
				itemW = sz
			} else if totalStretch > 0 {
				s := item.stretch
				if s == 0 {
					s = 1
				}
				itemW = flexibleW * (float32(s) / float32(totalStretch))
			}

			itemH := availH
			if fp, ok := item.widget.(fixedSizeProvider); ok && fp.FixedHeight() > 0 {
				itemH = min(fp.FixedHeight(), availH)
			}

			item.widget.SetBounds(QRect{
				X: currentX,
				Y: availY,
				W: itemW,
				H: itemH,
			})
			currentX += itemW + l.spacing
		}
	}
}

func (l *QBoxLayout) contentPreferredSize() (float32, float32) {
	if l.fixedWidth > 0 && l.fixedHeight > 0 {
		return l.fixedWidth, l.fixedHeight
	}

	count := len(l.items)
	if count == 0 {
		return l.margins.Left + l.margins.Right, l.margins.Top + l.margins.Bottom
	}

	const fallbackItemSize float32 = 28.0
	var totalMain float32
	var maxCross float32

	for _, item := range l.items {
		var itemW, itemH float32

		if item.isFixed {
			if l.direction == QDirectionVertical {
				itemH = item.fixedSize
			} else {
				itemW = item.fixedSize
			}
		}
		if fp, ok := item.widget.(fixedSizeProvider); ok {
			if fw := fp.FixedWidth(); fw > 0 {
				itemW = fw
			}
			if fh := fp.FixedHeight(); fh > 0 {
				itemH = fh
			}
		}

		if cp, ok := item.widget.(contentSizeProvider); ok {
			cw, ch := cp.contentPreferredSize()
			if itemW == 0 {
				itemW = cw
			}
			if itemH == 0 {
				itemH = ch
			}
		}

		if l.direction == QDirectionVertical {
			if itemH == 0 {
				itemH = fallbackItemSize
			}
			totalMain += itemH
			if itemW > maxCross {
				maxCross = itemW
			}
		} else {
			if itemW == 0 {
				itemW = fallbackItemSize
			}
			totalMain += itemW
			if itemH > maxCross {
				maxCross = itemH
			}
		}
	}

	totalSpacing := l.spacing * float32(count-1)

	var prefW, prefH float32
	if l.direction == QDirectionVertical {
		prefW = maxCross + l.margins.Left + l.margins.Right
		prefH = totalMain + totalSpacing + l.margins.Top + l.margins.Bottom
	} else {
		prefW = totalMain + totalSpacing + l.margins.Left + l.margins.Right
		prefH = maxCross + l.margins.Top + l.margins.Bottom
	}

	if l.fixedWidth > 0 {
		prefW = l.fixedWidth
	}
	if l.fixedHeight > 0 {
		prefH = l.fixedHeight
	}
	return prefW, prefH
}
