package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

type QSplitter struct {
	QBaseWidget
	orientation QLayoutDirection
	widgets     []QWidget
	sizes       []float32
	handleWidth float32
	MinPaneSize float32

	hoveredHandle  int
	draggingHandle int
	dragStartPos   float32
	dragStartSizeA float32
	dragStartSizeB float32

	cursorEW      *sdl.Cursor
	cursorNS      *sdl.Cursor
	cursorDefault *sdl.Cursor
	cursorActive  bool

	SplitterMoved QSignal[struct{}]
}

func NewQSplitter(orientation QLayoutDirection) *QSplitter {
	cEW, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_EW_RESIZE)
	cNS, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_NS_RESIZE)
	cDef, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_DEFAULT)

	return &QSplitter{
		orientation:    orientation,
		handleWidth:    6.0,
		MinPaneSize:    30.0,
		hoveredHandle:  -1,
		draggingHandle: -1,
		cursorEW:       cEW,
		cursorNS:       cNS,
		cursorDefault:  cDef,
	}
}

func (s *QSplitter) AddWidget(w QWidget) {
	s.widgets = append(s.widgets, w)
	s.AddChild(w)

	b := s.GetBounds()
	totalAvail := s.totalAvailableSpace(b)
	count := len(s.widgets)
	s.sizes = make([]float32, count)
	if count > 0 && totalAvail > 0 {
		each := totalAvail / float32(count)
		for i := range s.sizes {
			s.sizes[i] = each
		}
	}
	s.updateLayout()
}

func (s *QSplitter) SetOrientation(o QLayoutDirection) {
	if s.orientation == o {
		return
	}
	s.orientation = o
	s.updateLayout()
}

func (s *QSplitter) Orientation() QLayoutDirection {
	return s.orientation
}

func (s *QSplitter) SetSizes(weights []float32) {
	if len(weights) != len(s.widgets) || len(weights) == 0 {
		return
	}
	var sum float32
	for _, w := range weights {
		if w > 0 {
			sum += w
		}
	}
	if sum <= 0 {
		return
	}

	b := s.GetBounds()
	totalAvail := s.totalAvailableSpace(b)
	if totalAvail <= 0 {
		s.sizes = append([]float32(nil), weights...)
		return
	}

	for i, w := range weights {
		if w < 0 {
			w = 0
		}
		s.sizes[i] = totalAvail * (w / sum)
	}
	s.updateLayout()
}

func (s *QSplitter) SetHandleWidth(width float32) {
	if width < 2 {
		width = 2
	}
	s.handleWidth = width
	s.updateLayout()
}

func (s *QSplitter) totalAvailableSpace(b QRect) float32 {
	count := len(s.widgets)
	if count == 0 {
		return 0
	}
	handlesTotal := s.handleWidth * float32(count-1)
	if s.orientation == QDirectionHorizontal {
		avail := b.W - handlesTotal
		if avail < 0 {
			return 0
		}
		return avail
	}
	avail := b.H - handlesTotal
	if avail < 0 {
		return 0
	}
	return avail
}

func (s *QSplitter) SetBounds(r QRect) {
	oldBounds := s.GetBounds()
	s.QBaseWidget.SetBounds(r)

	count := len(s.widgets)
	if count == 0 {
		return
	}

	newAvail := s.totalAvailableSpace(r)
	oldAvail := s.totalAvailableSpace(oldBounds)

	var currentSum float32
	for _, sz := range s.sizes {
		currentSum += sz
	}

	if currentSum > 0 && newAvail > 0 {
		scale := newAvail / currentSum
		for i := range s.sizes {
			s.sizes[i] *= scale
		}
	} else if oldAvail <= 0 && newAvail > 0 {
		each := newAvail / float32(count)
		for i := range s.sizes {
			s.sizes[i] = each
		}
	}

	s.updateLayout()
}

func (s *QSplitter) updateLayout() {
	count := len(s.widgets)
	if count == 0 {
		return
	}
	b := s.GetBounds()

	if s.orientation == QDirectionHorizontal {
		curX := b.X
		for i, w := range s.widgets {
			paneW := s.sizes[i]
			w.SetBounds(QRect{
				X: curX,
				Y: b.Y,
				W: paneW,
				H: b.H,
			})
			curX += paneW + s.handleWidth
		}
	} else {
		curY := b.Y
		for i, w := range s.widgets {
			paneH := s.sizes[i]
			w.SetBounds(QRect{
				X: b.X,
				Y: curY,
				W: b.W,
				H: paneH,
			})
			curY += paneH + s.handleWidth
		}
	}
}

func (s *QSplitter) handleRect(idx int) QRect {
	b := s.GetBounds()
	if s.orientation == QDirectionHorizontal {
		x := b.X
		for i := 0; i <= idx; i++ {
			x += s.sizes[i]
			if i < idx {
				x += s.handleWidth
			}
		}
		return QRect{X: x, Y: b.Y, W: s.handleWidth, H: b.H}
	}

	y := b.Y
	for i := 0; i <= idx; i++ {
		y += s.sizes[i]
		if i < idx {
			y += s.handleWidth
		}
	}
	return QRect{X: b.X, Y: y, W: b.W, H: s.handleWidth}
}

func (s *QSplitter) updateCursor(resizeActive bool) {
	if resizeActive && !s.cursorActive {
		if s.orientation == QDirectionHorizontal && s.cursorEW != nil {
			sdl.SetCursor(s.cursorEW)
			s.cursorActive = true
		} else if s.orientation == QDirectionVertical && s.cursorNS != nil {
			sdl.SetCursor(s.cursorNS)
			s.cursorActive = true
		}
	} else if !resizeActive && s.cursorActive {
		if s.cursorDefault != nil {
			sdl.SetCursor(s.cursorDefault)
		}
		s.cursorActive = false
	}
}

func (s *QSplitter) HandleEvent(event *sdl.Event) bool {
	handleCount := len(s.widgets) - 1

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()

		if s.draggingHandle >= 0 && s.draggingHandle < handleCount {
			idx := s.draggingHandle
			var curPos float32
			if s.orientation == QDirectionHorizontal {
				curPos = me.X
			} else {
				curPos = me.Y
			}

			delta := curPos - s.dragStartPos
			combined := s.dragStartSizeA + s.dragStartSizeB

			minSz := s.MinPaneSize
			if combined < minSz*2 {
				minSz = combined / 2
			}

			newA := s.dragStartSizeA + delta
			if newA < minSz {
				newA = minSz
			}
			if newA > combined-minSz {
				newA = combined - minSz
			}
			newB := combined - newA

			s.sizes[idx] = newA
			s.sizes[idx+1] = newB
			s.updateLayout()
			s.SplitterMoved.Emit(struct{}{})
			return true
		}

		s.hoveredHandle = -1
		for i := 0; i < handleCount; i++ {
			hr := s.handleRect(i)
			hitRect := hr
			if s.orientation == QDirectionHorizontal {
				hitRect.X -= 2
				hitRect.W += 4
			} else {
				hitRect.Y -= 2
				hitRect.H += 4
			}
			if hitRect.Contains(me.X, me.Y) {
				s.hoveredHandle = i
				break
			}
		}
		s.updateCursor(s.hoveredHandle >= 0)

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && s.hoveredHandle >= 0 && s.hoveredHandle < handleCount {
			idx := s.hoveredHandle
			s.draggingHandle = idx
			if s.orientation == QDirectionHorizontal {
				s.dragStartPos = be.X
			} else {
				s.dragStartPos = be.Y
			}
			s.dragStartSizeA = s.sizes[idx]
			s.dragStartSizeB = s.sizes[idx+1]
			s.updateCursor(true)
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && s.draggingHandle >= 0 {
			s.draggingHandle = -1
			s.updateCursor(s.hoveredHandle >= 0)
			return true
		}
	}

	return s.QBaseWidget.HandleEvent(event)
}

func (s *QSplitter) Draw(renderer *sdl.Renderer) {
	palette := currentPalette()
	for _, w := range s.widgets {
		w.Draw(renderer)
	}

	handleCount := len(s.widgets) - 1
	for i := 0; i < handleCount; i++ {
		hr := s.handleRect(i)
		rect := &sdl.FRect{X: hr.X, Y: hr.Y, W: hr.W, H: hr.H}

		handleColor := palette.disabledSurface
		if s.draggingHandle == i {
			handleColor = palette.accent
		} else if s.hoveredHandle == i {
			handleColor = palette.menuHover
		}
		if s.hasBackgroundColor {
			handleColor = s.backgroundColor
		}
		renderer.SetDrawColor(handleColor.R, handleColor.G, handleColor.B, handleColor.A)
		renderer.RenderFillRect(rect)

		renderer.SetDrawColor(palette.disabledText.R, palette.disabledText.G, palette.disabledText.B, palette.disabledText.A)
		if s.draggingHandle == i {
			renderer.SetDrawColor(palette.surface.R, palette.surface.G, palette.surface.B, palette.surface.A)
		}

		cx := hr.X + hr.W/2
		cy := hr.Y + hr.H/2
		if s.orientation == QDirectionHorizontal {
			for dy := float32(-6); dy <= 6; dy += 6 {
				renderer.RenderFillRect(&sdl.FRect{X: cx - 1, Y: cy + dy - 1, W: 2, H: 2})
			}
		} else {
			for dx := float32(-6); dx <= 6; dx += 6 {
				renderer.RenderFillRect(&sdl.FRect{X: cx + dx - 1, Y: cy - 1, W: 2, H: 2})
			}
		}
	}
}
