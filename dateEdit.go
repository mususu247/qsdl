package qsdl

import (
	"fmt"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
)

type dateSection int

const (
	dateSecYear dateSection = iota
	dateSecMonth
	dateSecDay
)

const (
	dateEditCalBtnW  float32 = 26
	dateEditStepBtnW float32 = 20
)

const (
	DateSepSlash  = "/"
	DateSepHyphen = "-"
	DateSepDot    = "."
)

type QDateEdit struct {
	QBaseWidget
	Enabled       bool
	ReadOnly      bool
	CalendarPopup bool

	date           time.Time
	minDate        time.Time
	maxDate        time.Time
	activeSec      dateSection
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

	DateChanged QSignal[time.Time]
}

// 57 Line.
func normalizeDate(t time.Time) time.Time {
	if t.IsZero() {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// 66 Line.
func NewQDateEdit() *QDateEdit {
	return NewQDateEditWithDate(time.Now())
}

// 71 Line.
func NewQDateEditWithDate(d time.Time) *QDateEdit {
	nd := normalizeDate(d)
	return &QDateEdit{
		Enabled:       true,
		CalendarPopup: true,
		date:          nd,
		minDate:       time.Date(1900, 1, 1, 0, 0, 0, 0, time.Local),
		maxDate:       time.Date(2100, 12, 31, 0, 0, 0, 0, time.Local),
		activeSec:     dateSecDay,
		viewYear:      nd.Year(),
		viewMonth:     nd.Month(),
	}
}

// 86 Line.
func (d *QDateEdit) Date() time.Time { return d.date }

// 89 Line.
func (d *QDateEdit) SetCalendarPopup(enable bool) {
	d.CalendarPopup = enable
	if !enable {
		d.popupOpen = false
	}
}

// 97 Line.
func (d *QDateEdit) SetMinimumDate(minD time.Time) {
	d.minDate = normalizeDate(minD)
	if d.maxDate.Before(d.minDate) {
		d.maxDate = d.minDate
	}
	d.SetDate(d.date)
}

// 106 Line.
func (d *QDateEdit) SetMaximumDate(maxD time.Time) {
	d.maxDate = normalizeDate(maxD)
	if d.minDate.After(d.maxDate) {
		d.minDate = d.maxDate
	}
	d.SetDate(d.date)
}

// 115 Line.
func (d *QDateEdit) SetDateRange(minD, maxD time.Time) {
	mn := normalizeDate(minD)
	mx := normalizeDate(maxD)
	if mx.Before(mn) {
		mx = mn
	}
	d.minDate = mn
	d.maxDate = mx
	d.SetDate(d.date)
}

// 127 Line.
func (d *QDateEdit) SetDate(newDate time.Time) {
	nd := normalizeDate(newDate)
	if nd.Before(d.minDate) {
		nd = d.minDate
	}
	if nd.After(d.maxDate) {
		nd = d.maxDate
	}
	if nd.Equal(d.date) {
		return
	}
	d.date = nd
	d.viewYear = nd.Year()
	d.viewMonth = nd.Month()
	d.DateChanged.Emit(d.date)
}

// 145 Line.
func (d *QDateEdit) SetEnabled(enabled bool) {
	d.Enabled = enabled
	if !enabled {
		d.hovered = false
		d.hoveredBtn = 0
		d.pressedBtn = 0
		d.popupOpen = false
		d.focused = false
	}
}

// 157 Line.
func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

// 162 Line.
func (d *QDateEdit) stepSection(delta int) {
	y, m, day := d.date.Year(), d.date.Month(), d.date.Day()
	switch d.activeSec {
	case dateSecYear:
		y += delta
		maxD := daysInMonth(y, m)
		if day > maxD {
			day = maxD
		}
	case dateSecMonth:
		next := time.Date(y, m+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
		y, m = next.Year(), next.Month()
		maxD := daysInMonth(y, m)
		if day > maxD {
			day = maxD
		}
	case dateSecDay:
		d.SetDate(d.date.AddDate(0, 0, delta))
		return
	}
	d.SetDate(time.Date(y, m, day, 0, 0, 0, 0, d.date.Location()))
}

// 186 Line.
func (d *QDateEdit) rightControlsRects(bounds QRect) (upRect, downRect, calRect QRect) {
	curRight := bounds.X + bounds.W - 1
	if d.CalendarPopup {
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

// 214 Line.
func (d *QDateEdit) resetDigitInput() {
	d.digitBuffer = 0
	d.digitCount = 0
}

type dateSectionLayout struct {
	sec  dateSection
	text string
	sep  string
	x    float32
	w    float32
}

// 228 Line.
func (d *QDateEdit) clearFocusOnly() {
	d.focused = false
	d.popupOpen = false
	d.resetDigitInput()
}

// 235 Line.
func (d *QDateEdit) sectionLayouts(bounds QRect) []dateSectionLayout {
	font := d.ResolveFont()
	dateSep := d.dateSeparator()

	parts := []dateSectionLayout{
		{sec: dateSecYear, text: fmt.Sprintf("%04d", d.date.Year()), sep: dateSep},
		{sec: dateSecMonth, text: fmt.Sprintf("%02d", int(d.date.Month())), sep: dateSep},
		{sec: dateSecDay, text: fmt.Sprintf("%02d", d.date.Day()), sep: ""},
	}

	const padX float32 = 8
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

// 269 Line.
func (d *QDateEdit) applyDigitKey(digit int) {
	d.digitBuffer = d.digitBuffer*10 + digit
	d.digitCount++

	y, m, day := d.date.Year(), d.date.Month(), d.date.Day()
	switch d.activeSec {
	case dateSecYear:
		if d.digitCount >= 4 {
			ny := clampInt(d.digitBuffer, d.minDate.Year(), d.maxDate.Year())
			maxD := daysInMonth(ny, m)
			if day > maxD {
				day = maxD
			}
			d.SetDate(time.Date(ny, m, day, 0, 0, 0, 0, d.date.Location()))
			d.resetDigitInput()
			d.activeSec = dateSecMonth
		}
	case dateSecMonth:
		if d.digitCount >= 2 || d.digitBuffer > 1 {
			nm := time.Month(clampInt(d.digitBuffer, 1, 12))
			maxD := daysInMonth(y, nm)
			if day > maxD {
				day = maxD
			}
			d.SetDate(time.Date(y, nm, day, 0, 0, 0, 0, d.date.Location()))
			d.resetDigitInput()
			d.activeSec = dateSecDay
		}
	case dateSecDay:
		maxD := daysInMonth(y, m)
		if d.digitCount >= 2 || d.digitBuffer*10 > maxD {
			nd := clampInt(d.digitBuffer, 1, maxD)
			d.SetDate(time.Date(y, m, nd, 0, 0, 0, 0, d.date.Location()))
			d.resetDigitInput()
		}
	}
}

// 308 Line.
func (d *QDateEdit) HandleEvent(event *sdl.Event) bool {
	if !d.Enabled {
		return false
	}

	bounds := d.GetBounds()
	upRect, downRect, calRect := d.rightControlsRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		d.hovered = bounds.Contains(me.X, me.Y)
		if d.CalendarPopup && calRect.Contains(me.X, me.Y) {
			d.hoveredBtn = 2
		} else if upRect.Contains(me.X, me.Y) {
			d.hoveredBtn = 1
		} else if downRect.Contains(me.X, me.Y) {
			d.hoveredBtn = -1
		} else {
			d.hoveredBtn = 0
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			d.focused = true
			if app := QApp(); app != nil {
				app.setFocusedInput(d)
			}
			d.resetDigitInput()

			if d.CalendarPopup && calRect.Contains(be.X, be.Y) {
				d.pressedBtn = 2
				d.popupOpen = !d.popupOpen
				if d.popupOpen {
					d.viewYear = d.date.Year()
					d.viewMonth = d.date.Month()
				}
				return true
			}
			if !d.ReadOnly && upRect.Contains(be.X, be.Y) {
				d.pressedBtn = 1
				d.stepSection(1)
				return true
			}
			if !d.ReadOnly && downRect.Contains(be.X, be.Y) {
				d.pressedBtn = -1
				d.stepSection(-1)
				return true
			}

			layouts := d.sectionLayouts(bounds)
			for i, item := range layouts {
				rightEdge := item.x + item.w + 4
				if i == len(layouts)-1 {
					rightEdge = upRect.X
				}
				if be.X < rightEdge {
					d.activeSec = item.sec
					break
				}
			}
			return true
		}

		if !d.popupOpen && d.focused {
			d.focused = false
			d.resetDigitInput()
			if app := QApp(); app != nil && app.focusedInput == d {
				app.focusedInput = nil
			}
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && d.pressedBtn != 0 {
			d.pressedBtn = 0
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if !d.ReadOnly && (d.hovered || d.focused) && !d.popupOpen {
			d.resetDigitInput()
			if we.Y > 0 {
				d.stepSection(1)
			} else if we.Y < 0 {
				d.stepSection(-1)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !d.focused || d.popupOpen {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_HOME:
			d.resetDigitInput()
			d.activeSec = dateSecYear
			return true
		case sdl.K_END:
			d.resetDigitInput()
			d.activeSec = dateSecDay
			return true
		case sdl.K_LEFT:
			d.resetDigitInput()
			if d.activeSec > dateSecYear {
				d.activeSec--
			}
			return true
		case sdl.K_RIGHT:
			d.resetDigitInput()
			if d.activeSec < dateSecDay {
				d.activeSec++
			}
			return true
		case sdl.K_UP:
			if !d.ReadOnly {
				d.resetDigitInput()
				d.stepSection(1)
			}
			return true
		case sdl.K_DOWN:
			if !d.ReadOnly {
				d.resetDigitInput()
				d.stepSection(-1)
			}
			return true
		case sdl.K_F4:
			if d.CalendarPopup {
				d.popupOpen = !d.popupOpen
			}
			return true
		}

		if !d.ReadOnly && ke.Key >= sdl.K_0 && ke.Key <= sdl.K_9 {
			d.applyDigitKey(int(ke.Key - sdl.K_0))
			return true
		}
	}
	return false
}

// 457 Line.
func (d *QDateEdit) Draw(renderer *sdl.Renderer) {
	bounds := d.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	bg := palette.surface
	if !d.Enabled {
		bg = palette.disabledSurface
	}
	if d.hasBackgroundColor {
		bg = d.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(rect)

	upRect, downRect, calRect := d.rightControlsRects(bounds)
	canEdit := d.Enabled && !d.ReadOnly

	d.drawMiniStepBtn(renderer, upRect, true, canEdit, d.hoveredBtn == 1, d.pressedBtn == 1, palette)
	d.drawMiniStepBtn(renderer, downRect, false, canEdit, d.hoveredBtn == -1, d.pressedBtn == -1, palette)

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(upRect.X, bounds.Y+1, upRect.X, bounds.Y+bounds.H-2)
	renderer.RenderLine(upRect.X, downRect.Y, upRect.X+upRect.W, downRect.Y)

	if d.CalendarPopup {
		calBg := palette.button
		iconCol := palette.text
		if !d.Enabled {
			calBg = palette.disabledSurface
			iconCol = palette.disabledText
		} else if d.popupOpen || d.pressedBtn == 2 {
			calBg = palette.buttonPressed
			iconCol = palette.accent
		} else if d.hoveredBtn == 2 {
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

	if font := d.ResolveFont(); font != nil {
		const padX float32 = 8
		rightLimit := upRect.X - 4
		availW := max(rightLimit-(bounds.X+padX), 0)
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
			if !d.Enabled {
				baseTextCol = palette.disabledText
			}

			for _, p := range d.sectionLayouts(bounds) {
				tc := baseTextCol
				if d.focused && d.Enabled && d.activeSec == p.sec {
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

	if (d.focused || d.popupOpen) && d.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(rect)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if d.hovered && d.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(rect)
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(rect)
	}
}

// 574 Line.
func (d *QDateEdit) drawMiniStepBtn(renderer *sdl.Renderer, r QRect, isUp, enabled, hovered, pressed bool, palette qThemePalette) {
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

// 610 Line.
func (d *QDateEdit) calendarPopupRect(windowBounds QRect) QRect {
	if !d.popupOpen || windowBounds.W <= 0 || windowBounds.H <= 0 {
		return QRect{}
	}
	bounds := d.GetBounds()
	const popW float32 = 248
	const popH float32 = 246

	x := clampFloat32(bounds.X, windowBounds.X, max(windowBounds.X, windowBounds.X+windowBounds.W-popW))
	y := bounds.Y + bounds.H + 2
	if y+popH > windowBounds.Y+windowBounds.H {
		y = max(windowBounds.Y, bounds.Y-popH-2)
	}
	return QRect{X: x, Y: y, W: popW, H: popH}
}

// 627 Line.
func (d *QDateEdit) handlePopupEvent(event *sdl.Event, windowBounds QRect) bool {
	if !d.popupOpen || !d.Enabled {
		return false
	}
	pop := d.calendarPopupRect(windowBounds)
	prevBtn := QRect{X: pop.X + 8, Y: pop.Y + 8, W: 26, H: 24}
	nextBtn := QRect{X: pop.X + pop.W - 34, Y: pop.Y + 8, W: 26, H: 24}
	todayBtn := QRect{X: pop.X + pop.W - 64, Y: pop.Y + pop.H - 30, W: 54, H: 22}

	gridX := pop.X + 10
	gridY := pop.Y + 62
	cellW := (pop.W - 20) / 7
	cellH := float32(24)

	firstWeekday := int(time.Date(d.viewYear, d.viewMonth, 1, 0, 0, 0, 0, time.Local).Weekday())
	totalDays := daysInMonth(d.viewYear, d.viewMonth)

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
		d.calHoverNav = 0
		d.calHoverDay = 0
		if prevBtn.Contains(me.X, me.Y) {
			d.calHoverNav = -1
		} else if nextBtn.Contains(me.X, me.Y) {
			d.calHoverNav = 1
		} else if todayBtn.Contains(me.X, me.Y) {
			d.calHoverNav = 2
		} else {
			d.calHoverDay = dayAt(me.X, me.Y)
		}
		return pop.Contains(me.X, me.Y)

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if !pop.Contains(be.X, be.Y) {
			if !d.GetBounds().Contains(be.X, be.Y) {
				d.popupOpen = false
				d.focused = false
			}
			return true
		}
		if prevBtn.Contains(be.X, be.Y) {
			nt := time.Date(d.viewYear, d.viewMonth-1, 1, 0, 0, 0, 0, time.Local)
			d.viewYear, d.viewMonth = nt.Year(), nt.Month()
			return true
		}
		if nextBtn.Contains(be.X, be.Y) {
			nt := time.Date(d.viewYear, d.viewMonth+1, 1, 0, 0, 0, 0, time.Local)
			d.viewYear, d.viewMonth = nt.Year(), nt.Month()
			return true
		}
		if todayBtn.Contains(be.X, be.Y) {
			if !d.ReadOnly {
				d.SetDate(time.Now())
			}
			d.popupOpen = false
			return true
		}
		if day := dayAt(be.X, be.Y); day > 0 {
			if !d.ReadOnly {
				d.SetDate(time.Date(d.viewYear, d.viewMonth, day, 0, 0, 0, 0, d.date.Location()))
			}
			d.popupOpen = false
			return true
		}
		return true

	case sdl.EVENT_KEY_DOWN:
		if event.KeyboardEvent().Key == sdl.K_ESCAPE {
			d.popupOpen = false
			return true
		}
	}
	return false
}

// 721 Line.
func (d *QDateEdit) drawPopup(renderer *sdl.Renderer, windowBounds QRect) {
	pop := d.calendarPopupRect(windowBounds)
	if pop.W <= 0 || pop.H <= 0 {
		return
	}
	palette := currentPalette()
	font := d.ResolveFont()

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
	if d.calHoverNav == -1 {
		prevFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, prevBtn, prevFill, palette.border)
	pw, ph := MeasureText(font, "<")
	RenderText(renderer, font, "<", prevBtn.X+(prevBtn.W-pw)/2, prevBtn.Y+(prevBtn.H-ph)/2, palette.text)

	nextFill := palette.button
	if d.calHoverNav == 1 {
		nextFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, nextBtn, nextFill, palette.border)
	nw, nh := MeasureText(font, ">")
	RenderText(renderer, font, ">", nextBtn.X+(nextBtn.W-nw)/2, nextBtn.Y+(nextBtn.H-nh)/2, palette.text)

	loc := d.calendarLocale()

	ymTitle := loc.formatYearMonth(d.viewYear, d.viewMonth)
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
	firstWeekday := int(time.Date(d.viewYear, d.viewMonth, 1, 0, 0, 0, 0, time.Local).Weekday())
	totalDays := daysInMonth(d.viewYear, d.viewMonth)

	today := normalizeDate(time.Now())
	for day := 1; day <= totalDays; day++ {
		idx := firstWeekday + day - 1
		row := idx / 7
		col := idx % 7
		cx := gridX + float32(col)*cellW
		cy := gridY + float32(row)*cellH
		cRect := sdl.FRect{X: cx + 1, Y: cy + 1, W: cellW - 2, H: cellH - 2}
		curDate := time.Date(d.viewYear, d.viewMonth, day, 0, 0, 0, 0, d.date.Location())
		isSelected := curDate.Equal(d.date)
		isToday := curDate.Equal(today)
		isHovered := day == d.calHoverDay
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

	todayRect := sdl.FRect{X: pop.X + pop.W - 64, Y: pop.Y + pop.H - 30, W: 54, H: 22}
	tFill := palette.button
	if d.calHoverNav == 2 {
		tFill = palette.buttonHover
	}
	drawSoftRoundedRect(renderer, todayRect, tFill, palette.border)
	todayLabel := loc.TodayText
	if todayLabel == "" {
		todayLabel = "Today"
	}
	tdw, tdh := MeasureText(font, todayLabel)
	RenderText(renderer, font, todayLabel, todayRect.X+(todayRect.W-tdw)/2, todayRect.Y+(todayRect.H-tdh)/2, palette.text)
}

// 830 Line.
func (d *QDateEdit) SetDateSeparator(sep string) {
	if sep == "" {
		sep = DateSepSlash
	}
	d.DateSeparator = sep
}

// 838 Line.
func (d *QDateEdit) dateSeparator() string {
	if d.DateSeparator == "" {
		return DateSepSlash
	}
	return d.DateSeparator
}

// 846 Line.
func (d *QDateEdit) SetCalendarLocale(loc QCalendarLocale) {
	d.CalendarLocale = loc
}

// 851 Line.
func (d *QDateEdit) calendarLocale() QCalendarLocale {
	if d.CalendarLocale.Weekdays[0] == "" {
		return CalendarLocaleJA
	}
	return d.CalendarLocale
}
