package qsdl

import (
	"math"

	"github.com/Zyko0/go-sdl3/sdl"
)

type QTickPosition int

const (
	QSliderNoTicks QTickPosition = iota
	QSliderTicksAbove
	QSliderTicksBelow
	QSliderTicksBothSides
)

const (
	sliderHandleRadius float32 = 8.5
	sliderTrackThick   float32 = 5.0
)

type QSlider struct {
	QBaseWidget
	orientation  QLayoutDirection
	Enabled      bool
	Minimum      int
	Maximum      int
	SingleStep   int
	PageStep     int
	TickPosition QTickPosition
	TickInterval int

	value         int
	hovered       bool
	handleHovered bool
	dragging      bool
	focused       bool

	ValueChanged   QSignal[int]
	SliderPressed  QSignal[struct{}]
	SliderMoved    QSignal[int]
	SliderReleased QSignal[struct{}]
}

func NewQSlider(orientation QLayoutDirection) *QSlider {
	return &QSlider{
		orientation: orientation,
		Enabled:     true,
		Minimum:     0,
		Maximum:     99,
		SingleStep:  1,
		PageStep:    10,
		value:       0,
	}
}

func (s *QSlider) SetOrientation(o QLayoutDirection)  { s.orientation = o }
func (s *QSlider) OrientationValue() QLayoutDirection { return s.orientation }
func (s *QSlider) SetSingleStep(step int) {
	if step > 0 {
		s.SingleStep = step
	}
}
func (s *QSlider) SetPageStep(step int) {
	if step > 0 {
		s.PageStep = step
	}
}

func (s *QSlider) SizeHint() (float32, float32) {
	if s.orientation == QDirectionVertical {
		return 28, 120
	}
	return 140, 28
}

func (s *QSlider) Value() int                    { return s.value }
func (s *QSlider) Orientation() QLayoutDirection { return s.orientation }

func (s *QSlider) SetRange(minVal, maxVal int) {
	if maxVal < minVal {
		maxVal = minVal
	}
	s.Minimum = minVal
	s.Maximum = maxVal
	s.SetValue(s.value)
}

func (s *QSlider) SetMinimum(minVal int) {
	s.Minimum = minVal
	if s.Maximum < minVal {
		s.Maximum = minVal
	}
	s.SetValue(s.value)
}

func (s *QSlider) SetMaximum(maxVal int) {
	s.Maximum = maxVal
	if s.Minimum > maxVal {
		s.Minimum = maxVal
	}
	s.SetValue(s.value)
}

func (s *QSlider) SetTickPosition(pos QTickPosition) { s.TickPosition = pos }

func (s *QSlider) SetTickInterval(interval int) {
	if interval >= 0 {
		s.TickInterval = interval
	}
}

func (s *QSlider) SetEnabled(enabled bool) {
	s.Enabled = enabled
	if !enabled {
		s.hovered = false
		s.handleHovered = false
		s.dragging = false
		s.focused = false
	}
}

func (s *QSlider) SetValue(val int) {
	clamped := clampInt(val, s.Minimum, s.Maximum)
	if s.value == clamped {
		return
	}
	s.value = clamped
	s.ValueChanged.Emit(s.value)
}

func (s *QSlider) ratio() float32 {
	span := s.Maximum - s.Minimum
	if span <= 0 {
		return 0
	}
	return clampFloat32(float32(s.value-s.Minimum)/float32(span), 0, 1)
}

func (s *QSlider) geometryMetrics(bounds QRect) (trackStart, trackEnd, trackCenter, handleX, handleY float32) {
	pad := sliderHandleRadius + 4
	if s.orientation == QDirectionHorizontal {
		trackStart = bounds.X + pad
		trackEnd = max(bounds.X+bounds.W-pad, trackStart)
		trackCenter = bounds.Y + bounds.H/2
		switch s.TickPosition {
		case QSliderTicksAbove:
			trackCenter += 3
		case QSliderTicksBelow:
			trackCenter -= 3
		}
		handleX = trackStart + (trackEnd-trackStart)*s.ratio()
		handleY = trackCenter
	} else {
		trackStart = bounds.Y + pad
		trackEnd = max(bounds.Y+bounds.H-pad, trackStart)
		trackCenter = bounds.X + bounds.W/2
		switch s.TickPosition {
		case QSliderTicksAbove:
			trackCenter += 3
		case QSliderTicksBelow:
			trackCenter -= 3
		}
		handleX = trackCenter
		handleY = trackEnd - (trackEnd-trackStart)*s.ratio()
	}
	return
}

func (s *QSlider) valueFromPos(px, py float32) int {
	bounds := s.GetBounds()
	trackStart, trackEnd, _, _, _ := s.geometryMetrics(bounds)
	spanPx := trackEnd - trackStart
	if spanPx <= 0 || s.Maximum <= s.Minimum {
		return s.Minimum
	}
	var r float32
	if s.orientation == QDirectionHorizontal {
		r = clampFloat32((px-trackStart)/spanPx, 0, 1)
	} else {
		r = clampFloat32((trackEnd-py)/spanPx, 0, 1)
	}
	raw := float64(s.Minimum) + float64(r)*float64(s.Maximum-s.Minimum)
	return clampInt(int(math.Round(raw)), s.Minimum, s.Maximum)
}

func (s *QSlider) isPointOnHandle(px, py float32) bool {
	_, _, _, hx, hy := s.geometryMetrics(s.GetBounds())
	dx := px - hx
	dy := py - hy
	hitR := sliderHandleRadius + 3
	return dx*dx+dy*dy <= hitR*hitR
}

func (s *QSlider) HandleEvent(event *sdl.Event) bool {
	if !s.Enabled {
		return false
	}

	bounds := s.GetBounds()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		s.hovered = bounds.Contains(me.X, me.Y)
		s.handleHovered = s.isPointOnHandle(me.X, me.Y)

		if s.dragging {
			next := s.valueFromPos(me.X, me.Y)
			if next != s.value {
				s.SetValue(next)
				s.SliderMoved.Emit(s.value)
			}
			return true
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if bounds.Contains(be.X, be.Y) {
				s.focused = true
				s.dragging = true
				s.SliderPressed.Emit(struct{}{})
				if !s.isPointOnHandle(be.X, be.Y) {
					next := s.valueFromPos(be.X, be.Y)
					s.SetValue(next)
					s.SliderMoved.Emit(s.value)
				}
				return true
			}
			s.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && s.dragging {
			s.dragging = false
			s.SliderReleased.Emit(struct{}{})
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if s.hovered || s.focused {
			if we.Y > 0 {
				s.SetValue(s.value + s.SingleStep)
			} else if we.Y < 0 {
				s.SetValue(s.value - s.SingleStep)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !s.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_RIGHT, sdl.K_UP:
			s.SetValue(s.value + s.SingleStep)
			return true
		case sdl.K_LEFT, sdl.K_DOWN:
			s.SetValue(s.value - s.SingleStep)
			return true
		case sdl.K_PAGEUP:
			s.SetValue(s.value + s.PageStep)
			return true
		case sdl.K_PAGEDOWN:
			s.SetValue(s.value - s.PageStep)
			return true
		case sdl.K_HOME:
			s.SetValue(s.Minimum)
			return true
		case sdl.K_END:
			s.SetValue(s.Maximum)
			return true
		}
	}
	return false
}
func (s *QSlider) Draw(renderer *sdl.Renderer) {
	bounds := s.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	if s.hasBackgroundColor {
		bg := s.backgroundColor
		renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	trackStart, trackEnd, trackCenter, hx, hy := s.geometryMetrics(bounds)
	spanPx := trackEnd - trackStart
	if spanPx <= 0 {
		return
	}

	if s.TickPosition != QSliderNoTicks && s.Maximum > s.Minimum {
		s.drawTicks(renderer, trackStart, trackEnd, trackCenter, palette)
	}

	grooveBg := palette.border
	fillCol := palette.accent
	if !s.Enabled {
		grooveBg = palette.disabledSurface
		fillCol = palette.disabledText
	}

	if s.orientation == QDirectionHorizontal {
		gy := trackCenter - sliderTrackThick/2
		fillPill(renderer, trackStart, gy, spanPx, sliderTrackThick, grooveBg)

		filledW := hx - trackStart
		if filledW > 1 {
			fillPill(renderer, trackStart, gy, filledW, sliderTrackThick, fillCol)
		}
	} else {
		gx := trackCenter - sliderTrackThick/2
		renderer.SetDrawColor(grooveBg.R, grooveBg.G, grooveBg.B, grooveBg.A)
		renderer.RenderFillRect(&sdl.FRect{X: gx, Y: trackStart, W: sliderTrackThick, H: spanPx})

		filledH := trackEnd - hy
		if filledH > 1 {
			renderer.SetDrawColor(fillCol.R, fillCol.G, fillCol.B, fillCol.A)
			renderer.RenderFillRect(&sdl.FRect{X: gx, Y: hy, W: sliderTrackThick, H: filledH})
		}
	}

	if s.Enabled && (s.dragging || s.handleHovered || s.focused) {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		ringCol := palette.accent
		ringCol.A = 50
		if s.dragging {
			ringCol.A = 80
		}
		fillCircle(renderer, hx, hy, sliderHandleRadius+4.5, ringCol)
		renderer.SetDrawBlendMode(prevMode)
	}

	handleBorder := palette.buttonBorder
	handleFill := palette.surface
	if !s.Enabled {
		handleBorder = palette.border
		handleFill = palette.disabledSurface
	} else if s.dragging {
		handleBorder = palette.accent
		handleFill = palette.buttonHover
	} else if s.handleHovered || s.focused {
		handleBorder = palette.accent
	}

	fillCircle(renderer, hx, hy, sliderHandleRadius, handleBorder)
	fillCircle(renderer, hx, hy, sliderHandleRadius-1.5, handleFill)

	if s.Enabled {
		dotCol := palette.accent
		if s.dragging {
			dotCol = palette.imeText
		}
		fillCircle(renderer, hx, hy, 3.0, dotCol)
	}
}

func (s *QSlider) drawTicks(renderer *sdl.Renderer, trackStart, trackEnd, trackCenter float32, palette qThemePalette) {
	interval := s.TickInterval
	if interval <= 0 {
		interval = s.PageStep
	}
	if interval <= 0 {
		interval = 1
	}

	tickCol := palette.border
	if !s.Enabled {
		tickCol = palette.disabledText
	}
	renderer.SetDrawColor(tickCol.R, tickCol.G, tickCol.B, tickCol.A)

	spanVal := float32(s.Maximum - s.Minimum)
	spanPx := trackEnd - trackStart
	const tickOffset float32 = sliderHandleRadius + 3
	const tickLen float32 = 4

	drawAbove := s.TickPosition == QSliderTicksAbove || s.TickPosition == QSliderTicksBothSides
	drawBelow := s.TickPosition == QSliderTicksBelow || s.TickPosition == QSliderTicksBothSides

	for v := s.Minimum; v <= s.Maximum; v += interval {
		r := float32(v-s.Minimum) / spanVal
		if s.orientation == QDirectionHorizontal {
			tx := trackStart + spanPx*r
			if drawAbove {
				renderer.RenderLine(tx, trackCenter-tickOffset-tickLen, tx, trackCenter-tickOffset)
			}
			if drawBelow {
				renderer.RenderLine(tx, trackCenter+tickOffset, tx, trackCenter+tickOffset+tickLen)
			}
		} else {
			ty := trackEnd - spanPx*r
			if drawAbove {
				renderer.RenderLine(trackCenter-tickOffset-tickLen, ty, trackCenter-tickOffset, ty)
			}
			if drawBelow {
				renderer.RenderLine(trackCenter+tickOffset, ty, trackCenter+tickOffset+tickLen, ty)
			}
		}
	}
}
