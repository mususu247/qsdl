package qsdl

import (
	"fmt"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
)

type dateTimeSection int

const (
	dtSecYear dateTimeSection = iota
	dtSecMonth
	dtSecDay
	dtSecHour
	dtSecMinute
	dtSecSecond
)

type dtSectionLayout struct {
	sec  dateTimeSection
	text string
	sep  string
	x    float32
	w    float32
}

type QDateTimeEdit struct {
	QBaseWidget
	Enabled        bool
	ReadOnly       bool
	CalendarPopup  bool
	DisplaySeconds bool

	dt             time.Time
	minDT          time.Time
	maxDT          time.Time
	activeSec      dateTimeSection
	focused        bool
	hovered        bool
	digitBuffer    int
	digitCount     int
	DateSeparator  string
	CalendarLocale QCalendarLocale

	hoveredBtn  int
	pressedBtn  int
	popupOpen   bool
	viewYear    int
	viewMonth   time.Month
	calHoverDay int
	calHoverNav int

	DateTimeChanged QSignal[time.Time]
	DateChanged     QSignal[time.Time]
	TimeChanged     QSignal[time.Time]
}

// 60 Line.
func normalizeDateTime(t time.Time) time.Time {
	if t.IsZero() {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.Local)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())
}

// 69 Line.
func NewQDateTimeEdit() *QDateTimeEdit {
	return NewQDateTimeEditWithDateTime(time.Now())
}

// 74 Line.
func NewQDateTimeEditWithDateTime(t time.Time) *QDateTimeEdit {
	ndt := normalizeDateTime(t)
	return &QDateTimeEdit{
		Enabled:       true,
		CalendarPopup: true,
		dt:            ndt,
		minDT:         time.Date(1900, 1, 1, 0, 0, 0, 0, time.Local),
		maxDT:         time.Date(2100, 12, 31, 23, 59, 59, 0, time.Local),
		activeSec:     dtSecDay,
		viewYear:      ndt.Year(),
		viewMonth:     ndt.Month(),
	}
}

// 89 Line.
func (w *QDateTimeEdit) DateTime() time.Time { return w.dt }
func (w *QDateTimeEdit) Date() time.Time     { return normalizeDate(w.dt) }
func (w *QDateTimeEdit) Time() time.Time     { return normalizeTimeOnly(w.dt) }

// 94 Line.
func (w *QDateTimeEdit) SetCalendarPopup(enable bool) {
	w.CalendarPopup = enable
	if !enable {
		w.popupOpen = false
	}
}

// 102 Line.
func (w *QDateTimeEdit) SetDisplaySeconds(show bool) {
	w.DisplaySeconds = show
	if !show && w.activeSec == dtSecSecond {
		w.activeSec = dtSecMinute
	}
}

// 110 Line.
func (w *QDateTimeEdit) SetMinimumDateTime(minT time.Time) {
	w.minDT = normalizeDateTime(minT)
	if w.maxDT.Before(w.minDT) {
		w.maxDT = w.minDT
	}
	w.SetDateTime(w.dt)
}

// 119 Line.
func (w *QDateTimeEdit) SetMaximumDateTime(maxT time.Time) {
	w.maxDT = normalizeDateTime(maxT)
	if w.minDT.After(w.maxDT) {
		w.minDT = w.maxDT
	}
	w.SetDateTime(w.dt)
}

// 128 Line.
func (w *QDateTimeEdit) SetDateTimeRange(minT, maxT time.Time) {
	mn := normalizeDateTime(minT)
	mx := normalizeDateTime(maxT)
	if mx.Before(mn) {
		mx = mn
	}
	w.minDT = mn
	w.maxDT = mx
	w.SetDateTime(w.dt)
}

// 140 Line.
func (w *QDateTimeEdit) SetDate(d time.Time) {
	nd := normalizeDate(d)
	w.SetDateTime(time.Date(nd.Year(), nd.Month(), nd.Day(), w.dt.Hour(), w.dt.Minute(), w.dt.Second(), 0, w.dt.Location()))
}

// 146目.
func (w *QDateTimeEdit) SetTime(t time.Time) {
	nt := normalizeTimeOnly(t)
	w.SetDateTime(time.Date(w.dt.Year(), w.dt.Month(), w.dt.Day(), nt.Hour(), nt.Minute(), nt.Second(), 0, w.dt.Location()))
}

// 152 Line.
func (w *QDateTimeEdit) SetDateTime(newDT time.Time) {
	ndt := normalizeDateTime(newDT)
	if ndt.Before(w.minDT) {
		ndt = w.minDT
	}
	if ndt.After(w.maxDT) {
		ndt = w.maxDT
	}
	if ndt.Equal(w.dt) {
		return
	}
	prev := w.dt
	w.dt = ndt
	w.viewYear = ndt.Year()
	w.viewMonth = ndt.Month()

	w.DateTimeChanged.Emit(w.dt)
	if prev.Year() != ndt.Year() || prev.Month() != ndt.Month() || prev.Day() != ndt.Day() {
		w.DateChanged.Emit(w.Date())
	}
	if prev.Hour() != ndt.Hour() || prev.Minute() != ndt.Minute() || prev.Second() != ndt.Second() {
		w.TimeChanged.Emit(w.Time())
	}
}

// 178 Line.
func (w *QDateTimeEdit) SetEnabled(enabled bool) {
	w.Enabled = enabled
	if !enabled {
		w.hovered = false
		w.hoveredBtn = 0
		w.pressedBtn = 0
		w.popupOpen = false
		w.focused = false
	}
}

// 190 Line.
func (w *QDateTimeEdit) maxSection() dateTimeSection {
	if w.DisplaySeconds {
		return dtSecSecond
	}
	return dtSecMinute
}

// 198 Line.
func (w *QDateTimeEdit) stepSection(delta int) {
	y, m, d := w.dt.Year(), w.dt.Month(), w.dt.Day()
	hr, mn, sc := w.dt.Hour(), w.dt.Minute(), w.dt.Second()
	loc := w.dt.Location()

	switch w.activeSec {
	case dtSecYear:
		y += delta
		if maxD := daysInMonth(y, m); d > maxD {
			d = maxD
		}
	case dtSecMonth:
		next := time.Date(y, m+time.Month(delta), 1, 0, 0, 0, 0, loc)
		y, m = next.Year(), next.Month()
		if maxD := daysInMonth(y, m); d > maxD {
			d = maxD
		}
	case dtSecDay:
		w.SetDateTime(w.dt.AddDate(0, 0, delta))
		return
	case dtSecHour:
		hr = (hr + delta + 24) % 24
	case dtSecMinute:
		mn = (mn + delta + 60) % 60
	case dtSecSecond:
		sc = (sc + delta + 60) % 60
	}
	w.SetDateTime(time.Date(y, m, d, hr, mn, sc, 0, loc))
}

// 229 Line.
func (w *QDateTimeEdit) rightControlsRects(bounds QRect) (upRect, downRect, calRect QRect) {
	curRight := bounds.X + bounds.W - 1
	if w.CalendarPopup {
		calRect = QRect{
			X: curRight - dateEditCalBtnW,
			Y: bounds.Y + 1,
			W: dateEditCalBtnW,
			H: max(bounds.H-2, 0),
		}
		curRight = calRect.X
	}
	halfH := max((bounds.H-2)/2, 0)
	upRect = QRect{
		X: curRight - dateEditStepBtnW,
		Y: bounds.Y + 1,
		W: dateEditStepBtnW,
		H: halfH,
	}
	downRect = QRect{
		X: curRight - dateEditStepBtnW,
		Y: bounds.Y + 1 + halfH,
		W: dateEditStepBtnW,
		H: max(bounds.H-2-halfH, 0),
	}
	return upRect, downRect, calRect
}

// 257 Line.
func (w *QDateTimeEdit) resetDigitInput() {
	w.digitBuffer = 0
	w.digitCount = 0
}

func (w *QDateTimeEdit) clearFocusOnly() {
	w.focused = false
	w.popupOpen = false
	w.resetDigitInput()
}

// 263 Line.
func (w *QDateTimeEdit) applyDigitKey(digit int) {
	w.digitBuffer = w.digitBuffer*10 + digit
	w.digitCount++

	y, m, d := w.dt.Year(), w.dt.Month(), w.dt.Day()
	hr, mn, sc := w.dt.Hour(), w.dt.Minute(), w.dt.Second()
	loc := w.dt.Location()

	switch w.activeSec {
	case dtSecYear:
		if w.digitCount >= 4 {
			ny := clampInt(w.digitBuffer, w.minDT.Year(), w.maxDT.Year())
			if maxD := daysInMonth(ny, m); d > maxD {
				d = maxD
			}
			w.SetDateTime(time.Date(ny, m, d, hr, mn, sc, 0, loc))
			w.resetDigitInput()
			w.activeSec = dtSecMonth
		}
	case dtSecMonth:
		if w.digitCount >= 2 || w.digitBuffer > 1 {
			nm := time.Month(clampInt(w.digitBuffer, 1, 12))
			if maxD := daysInMonth(y, nm); d > maxD {
				d = maxD
			}
			w.SetDateTime(time.Date(y, nm, d, hr, mn, sc, 0, loc))
			w.resetDigitInput()
			w.activeSec = dtSecDay
		}
	case dtSecDay:
		maxD := daysInMonth(y, m)
		if w.digitCount >= 2 || w.digitBuffer*10 > maxD {
			nd := clampInt(w.digitBuffer, 1, maxD)
			w.SetDateTime(time.Date(y, m, nd, hr, mn, sc, 0, loc))
			w.resetDigitInput()
			w.activeSec = dtSecHour
		}
	case dtSecHour:
		if w.digitCount >= 2 || w.digitBuffer > 2 {
			nh := clampInt(w.digitBuffer, 0, 23)
			w.SetDateTime(time.Date(y, m, d, nh, mn, sc, 0, loc))
			w.resetDigitInput()
			w.activeSec = dtSecMinute
		}
	case dtSecMinute:
		if w.digitCount >= 2 || w.digitBuffer > 5 {
			nmin := clampInt(w.digitBuffer, 0, 59)
			w.SetDateTime(time.Date(y, m, d, hr, nmin, sc, 0, loc))
			w.resetDigitInput()
			if w.DisplaySeconds {
				w.activeSec = dtSecSecond
			}
		}
	case dtSecSecond:
		if w.digitCount >= 2 || w.digitBuffer > 5 {
			nsc := clampInt(w.digitBuffer, 0, 59)
			w.SetDateTime(time.Date(y, m, d, hr, mn, nsc, 0, loc))
			w.resetDigitInput()
		}
	}
}

// 326 Line.
func (w *QDateTimeEdit) HandleEvent(event *sdl.Event) bool {
	if !w.Enabled {
		return false
	}

	bounds := w.GetBounds()
	upRect, downRect, calRect := w.rightControlsRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		w.hovered = bounds.Contains(me.X, me.Y)
		if w.CalendarPopup && calRect.Contains(me.X, me.Y) {
			w.hoveredBtn = 2
		} else if upRect.Contains(me.X, me.Y) {
			w.hoveredBtn = 1
		} else if downRect.Contains(me.X, me.Y) {
			w.hoveredBtn = -1
		} else {
			w.hoveredBtn = 0
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			w.focused = true
			if app := QApp(); app != nil {
				app.setFocusedInput(w)
			}
			w.resetDigitInput()

			if w.CalendarPopup && calRect.Contains(be.X, be.Y) {
				w.pressedBtn = 2
				w.popupOpen = !w.popupOpen
				if w.popupOpen {
					w.viewYear = w.dt.Year()
					w.viewMonth = w.dt.Month()
				}
				return true
			}
			if !w.ReadOnly && upRect.Contains(be.X, be.Y) {
				w.pressedBtn = 1
				w.stepSection(1)
				return true
			}
			if !w.ReadOnly && downRect.Contains(be.X, be.Y) {
				w.pressedBtn = -1
				w.stepSection(-1)
				return true
			}

			layouts := w.sectionLayouts(bounds)
			for i, item := range layouts {
				rightEdge := item.x + item.w + 3
				if i == len(layouts)-1 {
					rightEdge = upRect.X
				}
				if be.X < rightEdge {
					w.activeSec = item.sec
					break
				}
			}
			return true
		}

		if !w.popupOpen && w.focused {
			w.focused = false
			w.resetDigitInput()
			if app := QApp(); app != nil && app.focusedInput == w {
				app.focusedInput = nil
			}
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && w.pressedBtn != 0 {
			w.pressedBtn = 0
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if !w.ReadOnly && (w.hovered || w.focused) && !w.popupOpen {
			w.resetDigitInput()
			if we.Y > 0 {
				w.stepSection(1)
			} else if we.Y < 0 {
				w.stepSection(-1)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !w.focused || w.popupOpen {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_HOME:
			w.resetDigitInput()
			w.activeSec = dtSecYear
			return true
		case sdl.K_END:
			w.resetDigitInput()
			w.activeSec = w.maxSection()
			return true
		case sdl.K_LEFT:
			w.resetDigitInput()
			if w.activeSec > dtSecYear {
				w.activeSec--
			}
			return true
		case sdl.K_RIGHT:
			w.resetDigitInput()
			if w.activeSec < w.maxSection() {
				w.activeSec++
			}
			return true
		case sdl.K_UP:
			if !w.ReadOnly {
				w.resetDigitInput()
				w.stepSection(1)
			}
			return true
		case sdl.K_DOWN:
			if !w.ReadOnly {
				w.resetDigitInput()
				w.stepSection(-1)
			}
			return true
		case sdl.K_F4:
			if w.CalendarPopup {
				w.popupOpen = !w.popupOpen
			}
			return true
		}
		if !w.ReadOnly && ke.Key >= sdl.K_0 && ke.Key <= sdl.K_9 {
			w.applyDigitKey(int(ke.Key - sdl.K_0))
			return true
		}
	}
	return false
}

// 460 Line.
func (w *QDateTimeEdit) Draw(renderer *sdl.Renderer) {
	bounds := w.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	bg := palette.surface
	if !w.Enabled {
		bg = palette.disabledSurface
	}
	if w.hasBackgroundColor {
		bg = w.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(rect)

	upRect, downRect, calRect := w.rightControlsRects(bounds)
	canEdit := w.Enabled && !w.ReadOnly

	w.drawMiniStepBtn(renderer, upRect, true, canEdit, w.hoveredBtn == 1, w.pressedBtn == 1, palette)
	w.drawMiniStepBtn(renderer, downRect, false, canEdit, w.hoveredBtn == -1, w.pressedBtn == -1, palette)

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(upRect.X, bounds.Y+1, upRect.X, bounds.Y+bounds.H-2)
	renderer.RenderLine(upRect.X, downRect.Y, upRect.X+upRect.W, downRect.Y)

	if w.CalendarPopup {
		calBg := palette.button
		iconCol := palette.text
		if !w.Enabled {
			calBg = palette.disabledSurface
			iconCol = palette.disabledText
		} else if w.popupOpen || w.pressedBtn == 2 {
			calBg = palette.buttonPressed
			iconCol = palette.accent
		} else if w.hoveredBtn == 2 {
			calBg = palette.buttonHover
			iconCol = palette.accent
		}
		renderer.SetDrawColor(calBg.R, calBg.G, calBg.B, calBg.A)
		renderer.RenderFillRect(&sdl.FRect{X: calRect.X, Y: calRect.Y, W: calRect.W, H: calRect.H})

		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderLine(calRect.X, bounds.Y+1, calRect.X, bounds.Y+bounds.H-2)

		ix := calRect.X + (calRect.W-12)/2
		iy := calRect.Y + (calRect.H-11)/2
		renderer.SetDrawColor(iconCol.R, iconCol.G, iconCol.B, iconCol.A)
		renderer.RenderRect(&sdl.FRect{X: ix, Y: iy, W: 12, H: 11})
		renderer.RenderFillRect(&sdl.FRect{X: ix, Y: iy, W: 12, H: 3})
		renderer.RenderPoint(ix+3, iy+6)
		renderer.RenderPoint(ix+6, iy+6)
		renderer.RenderPoint(ix+9, iy+6)
		renderer.RenderPoint(ix+3, iy+8)
		renderer.RenderPoint(ix+6, iy+8)
	}

	if font := w.ResolveFont(); font != nil {
		const padX float32 = 6
		availW := max(upRect.X-(bounds.X+padX)-2, 0)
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
			if !w.Enabled {
				baseTextCol = palette.disabledText
			}

			for _, p := range w.sectionLayouts(bounds) {
				tc := baseTextCol
				if w.focused && w.Enabled && w.activeSec == p.sec {
					renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
					renderer.RenderFillRect(&sdl.FRect{
						X: p.x - 1,
						Y: textY,
						W: p.w + 2,
						H: fontH,
					})
					tc = selectionTextColor()
				}

				RenderText(renderer, font, p.text, p.x, textY, tc)

				if p.sep != "" && p.sep != " " {
					RenderText(renderer, font, p.sep, p.x+p.w, textY, palette.placeholder)
				}
			}

			restoreClip(renderer, prevClip)
		}
	}

	if (w.focused || w.popupOpen) && w.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(rect)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if w.hovered && w.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(rect)
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(rect)
	}
}

// 576 Line.
func (w *QDateTimeEdit) drawMiniStepBtn(renderer *sdl.Renderer, r QRect, isUp, enabled, hovered, pressed bool, palette qThemePalette) {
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

// 612 Line.
func (w *QDateTimeEdit) calendarPopupRect(windowBounds QRect) QRect {
	if !w.popupOpen || windowBounds.W <= 0 || windowBounds.H <= 0 {
		return QRect{}
	}
	bounds := w.GetBounds()
	const popW float32 = 248
	const popH float32 = 246

	x := clampFloat32(bounds.X, windowBounds.X, max(windowBounds.X, windowBounds.X+windowBounds.W-popW))
	y := bounds.Y + bounds.H + 2
	if y+popH > windowBounds.Y+windowBounds.H {
		y = max(windowBounds.Y, bounds.Y-popH-2)
	}
	return QRect{X: x, Y: y, W: popW, H: popH}
}

// 629 Line.
func (w *QDateTimeEdit) handlePopupEvent(event *sdl.Event, windowBounds QRect) bool {
	if !w.popupOpen || !w.Enabled {
		return false
	}
	pop := w.calendarPopupRect(windowBounds)
	prevBtn := QRect{X: pop.X + 8, Y: pop.Y + 8, W: 26, H: 24}
	nextBtn := QRect{X: pop.X + pop.W - 34, Y: pop.Y + 8, W: 26, H: 24}
	nowBtn := QRect{X: pop.X + pop.W - 64, Y: pop.Y + pop.H - 30, W: 54, H: 22}

	gridX := pop.X + 10
	gridY := pop.Y + 62
	cellW := (pop.W - 20) / 7
	cellH := float32(24)

	firstWeekday := int(time.Date(w.viewYear, w.viewMonth, 1, 0, 0, 0, 0, time.Local).Weekday())
	totalDays := daysInMonth(w.viewYear, w.viewMonth)

	dayAt := func(px, py float32) int {
		if px < gridX || px >= gridX+cellW*7 || py < gridY || py >= gridY+cellH*6 {
			return 0
		}
		col := int((px - gridX) / cellW)
		row := int((py - gridY) / cellH)
		day := row*7 + col - firstWeekday + 1
		if day < 1 || day > totalDays {
			return 0
		}
		return day
	}

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		w.calHoverNav = 0
		w.calHoverDay = 0
		if prevBtn.Contains(me.X, me.Y) {
			w.calHoverNav = -1
		} else if nextBtn.Contains(me.X, me.Y) {
			w.calHoverNav = 1
		} else if nowBtn.Contains(me.X, me.Y) {
			w.calHoverNav = 2
		} else {
			w.calHoverDay = dayAt(me.X, me.Y)
		}
		return pop.Contains(me.X, me.Y)

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if !pop.Contains(be.X, be.Y) {
			if !w.GetBounds().Contains(be.X, be.Y) {
				w.popupOpen = false
				w.focused = false
			}
			return true
		}
		if prevBtn.Contains(be.X, be.Y) {
			nt := time.Date(w.viewYear, w.viewMonth-1, 1, 0, 0, 0, 0, time.Local)
			w.viewYear, w.viewMonth = nt.Year(), nt.Month()
			return true
		}
		if nextBtn.Contains(be.X, be.Y) {
			nt := time.Date(w.viewYear, w.viewMonth+1, 1, 0, 0, 0, 0, time.Local)
			w.viewYear, w.viewMonth = nt.Year(), nt.Month()
			return true
		}
		if nowBtn.Contains(be.X, be.Y) {
			if !w.ReadOnly {
				w.SetDateTime(time.Now())
			}
			w.popupOpen = false
			return true
		}
		if day := dayAt(be.X, be.Y); day > 0 {
			if !w.ReadOnly {
				w.SetDate(time.Date(w.viewYear, w.viewMonth, day, 0, 0, 0, 0, w.dt.Location()))
			}
			w.popupOpen = false
			return true
		}
		return true

	case sdl.EVENT_KEY_DOWN:
		if event.KeyboardEvent().Key == sdl.K_ESCAPE {
			w.popupOpen = false
			return true
		}
	}
	return false
}

// 723 Line.
func (w *QDateTimeEdit) drawPopup(renderer *sdl.Renderer, windowBounds QRect) {
	pop := w.calendarPopupRect(windowBounds)
	if pop.W <= 0 || pop.H <= 0 {
		return
	}
	palette := currentPalette()
	font := w.ResolveFont()

	drawMenuShadow(renderer, pop)

	renderer.SetDrawColor(palette.menu.R, palette.menu.G, palette.menu.B, palette.menu.A)
	renderer.RenderFillRect(&sdl.FRect{X: pop.X, Y: pop.Y, W: pop.W, H: pop.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, palette.menuBorder.A)
	renderer.RenderRect(&sdl.FRect{X: pop.X, Y: pop.Y, W: pop.W, H: pop.H})

	if font == nil {
		return
	}

	prevBtn := sdl.FRect{X: pop.X + 8, Y: pop.Y + 8, W: 26, H: 24}
	nextBtn := sdl.FRect{X: pop.X + pop.W - 34, Y: pop.Y + 8, W: 26, H: 24}

	prevFill := palette.button
	if w.calHoverNav == -1 {
		prevFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, prevBtn, prevFill, palette.border)
	pw, ph := MeasureText(font, "<")
	RenderText(renderer, font, "<", prevBtn.X+(prevBtn.W-pw)/2, prevBtn.Y+(prevBtn.H-ph)/2, palette.text)

	nextFill := palette.button
	if w.calHoverNav == 1 {
		nextFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, nextBtn, nextFill, palette.border)
	nw, nh := MeasureText(font, ">")
	RenderText(renderer, font, ">", nextBtn.X+(nextBtn.W-nw)/2, nextBtn.Y+(nextBtn.H-nh)/2, palette.text)

	loc := w.calendarLocale()

	ymTitle := loc.formatYearMonth(w.viewYear, w.viewMonth)
	tw, th := MeasureText(font, ymTitle)
	RenderText(renderer, font, ymTitle, pop.X+(pop.W-tw)/2, pop.Y+8+(24-th)/2, palette.text)

	gridX := pop.X + 10
	cellW := (pop.W - 20) / 7
	for c, wd := range loc.Weekdays {
		ww, wh := MeasureText(font, wd)
		wCol := palette.placeholder
		switch c {
		case 0:
			wCol = sdl.Color{R: 210, G: 75, B: 75, A: 255}
		case 6:
			wCol = palette.accent
		}
		RenderText(renderer, font, wd, gridX+float32(c)*cellW+(cellW-ww)/2, pop.Y+38+(20-wh)/2, wCol)
	}

	gridY := pop.Y + 62
	cellH := float32(24)
	firstWeekday := int(time.Date(w.viewYear, w.viewMonth, 1, 0, 0, 0, 0, time.Local).Weekday())
	totalDays := daysInMonth(w.viewYear, w.viewMonth)
	today := normalizeDate(time.Now())
	selectedDay := w.Date()

	for day := 1; day <= totalDays; day++ {
		idx := firstWeekday + day - 1
		row := idx / 7
		col := idx % 7
		cx := gridX + float32(col)*cellW
		cy := gridY + float32(row)*cellH
		cRect := sdl.FRect{X: cx + 1, Y: cy + 1, W: cellW - 2, H: cellH - 2}

		curDate := time.Date(w.viewYear, w.viewMonth, day, 0, 0, 0, 0, w.dt.Location())
		isSelected := curDate.Equal(selectedDay)
		isToday := curDate.Equal(today)
		isHovered := day == w.calHoverDay

		if isSelected {
			drawSoftRoundedRect(renderer, cRect, palette.accent, palette.accent)
		} else if isHovered {
			drawSoftRoundedRect(renderer, cRect, palette.menuHover, palette.accent)
		} else if isToday {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
			renderer.RenderRect(&cRect)
		}

		dayStr := fmt.Sprintf("%d", day)
		dw, dh := MeasureText(font, dayStr)
		dCol := palette.text
		if isSelected {
			dCol = selectionTextColor()
		} else if col == 0 {
			dCol = sdl.Color{R: 210, G: 75, B: 75, A: 255}
		}
		RenderText(renderer, font, dayStr, cx+(cellW-dw)/2, cy+(cellH-dh)/2, dCol)
	}

	nowRect := sdl.FRect{X: pop.X + pop.W - 64, Y: pop.Y + pop.H - 30, W: 54, H: 22}
	nFill := palette.button
	if w.calHoverNav == 2 {
		nFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, nowRect, nFill, palette.border)
	nowLabel := loc.NowText
	if nowLabel == "" {
		nowLabel = "Now"
	}
	nw2, nh2 := MeasureText(font, nowLabel)
	RenderText(renderer, font, nowLabel, nowRect.X+(nowRect.W-nw2)/2, nowRect.Y+(nowRect.H-nh2)/2, palette.text)
}

// 836 Line.
func (w *QDateTimeEdit) SetDateSeparator(sep string) {
	if sep == "" {
		sep = DateSepSlash
	}
	w.DateSeparator = sep
}

// 844 Line.
func (w *QDateTimeEdit) dateSeparator() string {
	if w.DateSeparator == "" {
		return DateSepSlash
	}
	return w.DateSeparator
}

// 852 Line.
func (w *QDateTimeEdit) SetCalendarLocale(loc QCalendarLocale) {
	w.CalendarLocale = loc
}

// 857 Line.
func (w *QDateTimeEdit) calendarLocale() QCalendarLocale {
	if w.CalendarLocale.Weekdays[0] == "" {
		return CalendarLocaleJA
	}
	return w.CalendarLocale
}

// 865 Line.
func (w *QDateTimeEdit) sectionLayouts(bounds QRect) []dtSectionLayout {
	font := w.ResolveFont()
	dateSep := w.dateSeparator()

	parts := []dtSectionLayout{
		{sec: dtSecYear, text: fmt.Sprintf("%04d", w.dt.Year()), sep: dateSep},
		{sec: dtSecMonth, text: fmt.Sprintf("%02d", int(w.dt.Month())), sep: dateSep},
		{sec: dtSecDay, text: fmt.Sprintf("%02d", w.dt.Day()), sep: " "},
		{sec: dtSecHour, text: fmt.Sprintf("%02d", w.dt.Hour()), sep: ":"},
		{sec: dtSecMinute, text: fmt.Sprintf("%02d", w.dt.Minute()), sep: ""},
	}
	if w.DisplaySeconds {
		parts[4].sep = ":"
		parts = append(parts, dtSectionLayout{sec: dtSecSecond, text: fmt.Sprintf("%02d", w.dt.Second()), sep: ""})
	}

	const padX float32 = 6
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
			if parts[i].sep == " " {
				curX += sw + 2
			} else {
				curX += sw
			}
		}
	}
	return parts
}
