package qsdl

import (
	"fmt"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
)

type timeSection int

const (
	timeSecHour timeSection = iota
	timeSecMinute
	timeSecSecond
)

type timeSectionLayout struct {
	sec  timeSection
	text string
	sep  string
	x    float32
	w    float32
}

const timeEditStepBtnW float32 = 22

type QTimeEdit struct {
	QBaseWidget
	Enabled        bool
	ReadOnly       bool
	DisplaySeconds bool

	tm          time.Time
	minTime     time.Time
	maxTime     time.Time
	activeSec   timeSection
	focused     bool
	hovered     bool
	digitBuffer int
	digitCount  int

	hoveredBtn     int
	pressedBtn     int
	pressStartTick uint64
	lastRepeatTick uint64

	TimeChanged QSignal[time.Time]
}

// 51 Line.
func normalizeTimeOnly(t time.Time) time.Time {
	if t.IsZero() {
		now := time.Now()
		return time.Date(2000, 1, 1, now.Hour(), now.Minute(), now.Second(), 0, time.Local)
	}
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

// 60 Line.
func NewQTimeEdit() *QTimeEdit {
	return NewQTimeEditWithTime(time.Now())
}

// 65 Line.
func NewQTimeEditWithTime(t time.Time) *QTimeEdit {
	nt := normalizeTimeOnly(t)
	return &QTimeEdit{
		Enabled:   true,
		tm:        nt,
		minTime:   time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local),
		maxTime:   time.Date(2000, 1, 1, 23, 59, 59, 0, time.Local),
		activeSec: timeSecHour,
	}
}

// 77 Line.
func (te *QTimeEdit) Time() time.Time { return te.tm }

// 80 Line.
func (te *QTimeEdit) SetDisplaySeconds(show bool) {
	te.DisplaySeconds = show
	if !show && te.activeSec == timeSecSecond {
		te.activeSec = timeSecMinute
	}
}

// 88 Line.
func (te *QTimeEdit) SetMinimumTime(minT time.Time) {
	te.minTime = normalizeTimeOnly(minT)
	if te.maxTime.Before(te.minTime) {
		te.maxTime = te.minTime
	}
	te.SetTime(te.tm)
}

// 97 Line.
func (te *QTimeEdit) SetMaximumTime(maxT time.Time) {
	te.maxTime = normalizeTimeOnly(maxT)
	if te.minTime.After(te.maxTime) {
		te.minTime = te.maxTime
	}
	te.SetTime(te.tm)
}

// 106 Line.
func (te *QTimeEdit) SetTimeRange(minT, maxT time.Time) {
	mn := normalizeTimeOnly(minT)
	mx := normalizeTimeOnly(maxT)
	if mx.Before(mn) {
		mx = mn
	}
	te.minTime = mn
	te.maxTime = mx
	te.SetTime(te.tm)
}

// 118 Line.
func (te *QTimeEdit) SetTime(newTime time.Time) {
	nt := normalizeTimeOnly(newTime)
	if nt.Before(te.minTime) {
		nt = te.minTime
	}
	if nt.After(te.maxTime) {
		nt = te.maxTime
	}
	if nt.Equal(te.tm) {
		return
	}
	te.tm = nt
	te.TimeChanged.Emit(te.tm)
}

// 134 Line.
func (te *QTimeEdit) SetEnabled(enabled bool) {
	te.Enabled = enabled
	if !enabled {
		te.hovered = false
		te.hoveredBtn = 0
		te.pressedBtn = 0
		te.focused = false
	}
}

// 145 Line.
func (te *QTimeEdit) stepSection(delta int) {
	h, m, s := te.tm.Hour(), te.tm.Minute(), te.tm.Second()
	switch te.activeSec {
	case timeSecHour:
		h = (h + delta + 24) % 24
	case timeSecMinute:
		m = (m + delta + 60) % 60
	case timeSecSecond:
		s = (s + delta + 60) % 60
	}
	te.SetTime(time.Date(2000, 1, 1, h, m, s, 0, time.Local))
}

// 159 Line.
func (te *QTimeEdit) stepButtonRects(bounds QRect) (upRect, downRect QRect) {
	bx := bounds.X + bounds.W - timeEditStepBtnW - 1
	halfH := max((bounds.H-2)/2, 0)
	upRect = QRect{X: bx, Y: bounds.Y + 1, W: timeEditStepBtnW, H: halfH}
	downRect = QRect{X: bx, Y: bounds.Y + 1 + halfH, W: timeEditStepBtnW, H: max(bounds.H-2-halfH, 0)}
	return upRect, downRect
}

// 168 Line.
func (te *QTimeEdit) sectionLayouts(bounds QRect) []timeSectionLayout {
	font := te.ResolveFont()

	parts := []timeSectionLayout{
		{sec: timeSecHour, text: fmt.Sprintf("%02d", te.tm.Hour()), sep: ":"},
		{sec: timeSecMinute, text: fmt.Sprintf("%02d", te.tm.Minute()), sep: ""},
	}
	if te.DisplaySeconds {
		parts[1].sep = ":"
		parts = append(parts, timeSectionLayout{sec: timeSecSecond, text: fmt.Sprintf("%02d", te.tm.Second()), sep: ""})
	}

	const padX float32 = 10
	curX := bounds.X + padX

	for i := range parts {
		pw := float32(len(parts[i].text)) * 8
		if font != nil {
			pw, _ = MeasureText(font, parts[i].text)
		}
		parts[i].x = curX
		parts[i].w = pw
		curX += pw

		if parts[i].sep != "" {
			sw := float32(len(parts[i].sep)) * 8
			if font != nil {
				sw, _ = MeasureText(font, parts[i].sep)
			}
			curX += sw + 4
		}
	}
	return parts
}

// 204 Line.
func (te *QTimeEdit) resetDigitInput() {
	te.digitBuffer = 0
	te.digitCount = 0
}

// 210 Line.
func (te *QTimeEdit) clearFocusOnly() {
	te.focused = false
	te.resetDigitInput()
}

// 216 Line.
func (te *QTimeEdit) applyDigitKey(digit int) {
	te.digitBuffer = te.digitBuffer*10 + digit
	te.digitCount++

	h, m, s := te.tm.Hour(), te.tm.Minute(), te.tm.Second()
	switch te.activeSec {
	case timeSecHour:
		if te.digitCount >= 2 || te.digitBuffer > 2 {
			nh := clampInt(te.digitBuffer, 0, 23)
			te.SetTime(time.Date(2000, 1, 1, nh, m, s, 0, time.Local))
			te.resetDigitInput()
			te.activeSec = timeSecMinute
		}
	case timeSecMinute:
		if te.digitCount >= 2 || te.digitBuffer > 5 {
			nm := clampInt(te.digitBuffer, 0, 59)
			te.SetTime(time.Date(2000, 1, 1, h, nm, s, 0, time.Local))
			te.resetDigitInput()
			if te.DisplaySeconds {
				te.activeSec = timeSecSecond
			}
		}
	case timeSecSecond:
		if te.digitCount >= 2 || te.digitBuffer > 5 {
			ns := clampInt(te.digitBuffer, 0, 59)
			te.SetTime(time.Date(2000, 1, 1, h, m, ns, 0, time.Local))
			te.resetDigitInput()
		}
	}
}

// 248 Line.
func (te *QTimeEdit) maxSection() timeSection {
	if te.DisplaySeconds {
		return timeSecSecond
	}
	return timeSecMinute
}

// 256 Line.
func (te *QTimeEdit) HandleEvent(event *sdl.Event) bool {
	if !te.Enabled {
		return false
	}

	bounds := te.GetBounds()
	upRect, downRect := te.stepButtonRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		te.hovered = bounds.Contains(me.X, me.Y)
		if upRect.Contains(me.X, me.Y) {
			te.hoveredBtn = 1
		} else if downRect.Contains(me.X, me.Y) {
			te.hoveredBtn = -1
		} else {
			te.hoveredBtn = 0
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			te.focused = true
			if app := QApp(); app != nil {
				app.setFocusedInput(te)
			}
			te.resetDigitInput()

			if !te.ReadOnly && upRect.Contains(be.X, be.Y) {
				te.pressedBtn = 1
				te.pressStartTick = sdl.Ticks()
				te.lastRepeatTick = te.pressStartTick
				te.stepSection(1)
				return true
			}
			if !te.ReadOnly && downRect.Contains(be.X, be.Y) {
				te.pressedBtn = -1
				te.pressStartTick = sdl.Ticks()
				te.lastRepeatTick = te.pressStartTick
				te.stepSection(-1)
				return true
			}

			layouts := te.sectionLayouts(bounds)
			for i, item := range layouts {
				rightEdge := item.x + item.w + 4
				if i == len(layouts)-1 {
					rightEdge = upRect.X
				}
				if be.X < rightEdge {
					te.activeSec = item.sec
					break
				}
			}
			return true
		}

		if te.focused {
			te.focused = false
			te.resetDigitInput()
			if app := QApp(); app != nil && app.focusedInput == te {
				app.focusedInput = nil
			}
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && te.pressedBtn != 0 {
			te.pressedBtn = 0
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if !te.ReadOnly && (te.hovered || te.focused) {
			te.resetDigitInput()
			if we.Y > 0 {
				te.stepSection(1)
			} else if we.Y < 0 {
				te.stepSection(-1)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !te.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_HOME:
			te.resetDigitInput()
			te.activeSec = timeSecHour
			return true
		case sdl.K_END:
			te.resetDigitInput()
			te.activeSec = te.maxSection()
			return true
		case sdl.K_LEFT:
			te.resetDigitInput()
			if te.activeSec > timeSecHour {
				te.activeSec--
			}
			return true
		case sdl.K_RIGHT:
			te.resetDigitInput()
			if te.activeSec < te.maxSection() {
				te.activeSec++
			}
			return true
		case sdl.K_UP:
			if !te.ReadOnly {
				te.resetDigitInput()
				te.stepSection(1)
			}
			return true
		case sdl.K_DOWN:
			if !te.ReadOnly {
				te.resetDigitInput()
				te.stepSection(-1)
			}
			return true
		}

		if !te.ReadOnly && ke.Key >= sdl.K_0 && ke.Key <= sdl.K_9 {
			te.applyDigitKey(int(ke.Key - sdl.K_0))
			return true
		}
	}
	return false
}

// 393 Line.
func (te *QTimeEdit) Draw(renderer *sdl.Renderer) {
	bounds := te.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	if te.Enabled && !te.ReadOnly && te.pressedBtn != 0 {
		now := sdl.Ticks()
		if now-te.pressStartTick >= 350 && now-te.lastRepeatTick >= 70 {
			te.lastRepeatTick = now
			te.stepSection(te.pressedBtn)
		}
	}

	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	bg := palette.surface
	if !te.Enabled {
		bg = palette.disabledSurface
	}
	if te.hasBackgroundColor {
		bg = te.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(rect)

	upRect, downRect := te.stepButtonRects(bounds)
	canEdit := te.Enabled && !te.ReadOnly

	te.drawStepButton(renderer, upRect, true, canEdit, te.hoveredBtn == 1, te.pressedBtn == 1, palette)
	te.drawStepButton(renderer, downRect, false, canEdit, te.hoveredBtn == -1, te.pressedBtn == -1, palette)

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(upRect.X, bounds.Y+1, upRect.X, bounds.Y+bounds.H-2)
	renderer.RenderLine(upRect.X, downRect.Y, upRect.X+upRect.W, downRect.Y)

	if font := te.ResolveFont(); font != nil {
		const padX float32 = 10
		availW := max(upRect.X-(bounds.X+padX)-4, 0)
		if availW > 0 {
			prevClip, _ := renderer.ClipRect()
			renderer.SetClipRect(&sdl.Rect{
				X: int32(bounds.X + padX - 2),
				Y: int32(bounds.Y + 2),
				W: int32(availW + 4),
				H: int32(max(bounds.H-4, 0)),
			})

			fontH := float32(font.Height())
			textY := bounds.Y + (bounds.H-fontH)/2
			baseTextCol := palette.text
			if !te.Enabled {
				baseTextCol = palette.disabledText
			}

			for _, p := range te.sectionLayouts(bounds) {
				tc := baseTextCol
				if te.focused && te.Enabled && te.activeSec == p.sec {
					renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
					renderer.RenderFillRect(&sdl.FRect{
						X: p.x - 2,
						Y: textY,
						W: p.w + 4,
						H: fontH,
					})
					tc = selectionTextColor()
				}

				RenderText(renderer, font, p.text, p.x, textY, tc)

				if p.sep != "" {
					RenderText(renderer, font, p.sep, p.x+p.w+2, textY, palette.placeholder)
				}
			}

			restoreClip(renderer, prevClip)
		}
	}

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
}

// 487 Line.
func (te *QTimeEdit) drawStepButton(renderer *sdl.Renderer, r QRect, isUp, enabled, hovered, pressed bool, palette qThemePalette) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	bg := palette.button
	arrowCol := palette.text
	if !enabled {
		bg = palette.disabledSurface
		arrowCol = palette.disabledText
	} else if pressed {
		bg = palette.buttonPressed
		arrowCol = palette.accent
	} else if hovered {
		bg = palette.buttonHover
		arrowCol = palette.accent
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: r.X, Y: r.Y, W: r.W, H: r.H})

	renderer.SetDrawColor(arrowCol.R, arrowCol.G, arrowCol.B, arrowCol.A)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	if isUp {
		for dy := float32(-2); dy <= 2; dy += 1 {
			hw := dy + 2.0
			renderer.RenderLine(cx-hw, cy+dy, cx+hw, cy+dy)
		}
	} else {
		for dy := float32(-2); dy <= 2; dy += 1 {
			hw := 2.0 - dy
			renderer.RenderLine(cx-hw, cy+dy, cx+hw, cy+dy)
		}
	}
}
