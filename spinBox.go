package qsdl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
)

const spinBoxButtonW float32 = 22

type QSpinBox struct {
	QBaseWidget
	Enabled    bool
	ReadOnly   bool
	Minimum    int
	Maximum    int
	SingleStep int
	Prefix     string
	Suffix     string

	value   int
	focused bool
	hovered bool

	editing    bool
	editRunes  []rune
	editCursor int

	hoveredBtn     int
	pressedBtn     int
	pressStartTick uint64
	lastRepeatTick uint64

	ValueChanged QSignal[int]
}

func NewQSpinBox() *QSpinBox {
	return &QSpinBox{
		Enabled:    true,
		Minimum:    0,
		Maximum:    99,
		SingleStep: 1,
		value:      0,
	}
}

func (s *QSpinBox) Value() int { return s.value }

func (s *QSpinBox) SetRange(minVal, maxVal int) {
	if maxVal < minVal {
		maxVal = minVal
	}
	s.Minimum = minVal
	s.Maximum = maxVal
	s.SetValue(s.value)
}

func (s *QSpinBox) SetMinimum(minVal int) {
	s.Minimum = minVal
	if s.Maximum < minVal {
		s.Maximum = minVal
	}
	s.SetValue(s.value)
}

func (s *QSpinBox) SetMaximum(maxVal int) {
	s.Maximum = maxVal
	if s.Minimum > maxVal {
		s.Minimum = maxVal
	}
	s.SetValue(s.value)
}

func (s *QSpinBox) SetSingleStep(step int) {
	if step > 0 {
		s.SingleStep = step
	}
}

func (s *QSpinBox) SetPrefix(prefix string) { s.Prefix = prefix }
func (s *QSpinBox) SetSuffix(suffix string) { s.Suffix = suffix }

func (s *QSpinBox) SetEnabled(enabled bool) {
	s.Enabled = enabled
	if !enabled {
		s.hovered = false
		s.hoveredBtn = 0
		s.pressedBtn = 0
		s.focused = false
		s.editing = false
	}
}

func (s *QSpinBox) SetValue(val int) {
	clamped := clampInt(val, s.Minimum, s.Maximum)
	if s.value == clamped {
		return
	}
	s.value = clamped
	if s.editing {
		s.editRunes = []rune(strconv.Itoa(s.value))
		s.editCursor = len(s.editRunes)
	}
	s.ValueChanged.Emit(s.value)
}

func (s *QSpinBox) StepUp() {
	s.commitEditText()
	s.SetValue(s.value + s.SingleStep)
}

func (s *QSpinBox) StepDown() {
	s.commitEditText()
	s.SetValue(s.value - s.SingleStep)
}

func (s *QSpinBox) buttonRects(bounds QRect) (upRect, downRect QRect) {
	bx := bounds.X + bounds.W - spinBoxButtonW - 1
	halfH := max((bounds.H-2)/2, 0)
	upRect = QRect{X: bx, Y: bounds.Y + 1, W: spinBoxButtonW, H: halfH}
	downRect = QRect{X: bx, Y: bounds.Y + 1 + halfH, W: spinBoxButtonW, H: max(bounds.H-2-halfH, 0)}
	return upRect, downRect
}

func (s *QSpinBox) clearFocusOnly() {
	s.commitEditText()
	s.focused = false
}

func (s *QSpinBox) startEditing(winID sdl.WindowID) {
	if s.ReadOnly || !s.Enabled {
		return
	}
	if !s.editing {
		s.editing = true
		s.editRunes = []rune(strconv.Itoa(s.value))
		s.editCursor = len(s.editRunes)
	}
	if app := QApp(); app != nil {
		app.setFocusedInput(s)
		if winID != 0 {
			if win := app.WindowByID(winID); win != nil {
				b := s.GetBounds()
				win.StartTextInput(&sdl.Rect{X: int32(b.X), Y: int32(b.Y), W: int32(b.W), H: int32(b.H)})
			}
		}
	}
}

func (s *QSpinBox) commitEditText() {
	if !s.editing {
		return
	}
	s.editing = false
	raw := strings.TrimSpace(string(s.editRunes))
	if raw == "" || raw == "-" {
		return
	}
	if parsed, err := strconv.Atoi(raw); err == nil {
		s.SetValue(parsed)
	}
}

func (s *QSpinBox) HandleEvent(event *sdl.Event) bool {
	if !s.Enabled {
		return false
	}

	bounds := s.GetBounds()
	upRect, downRect := s.buttonRects(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		s.hovered = bounds.Contains(me.X, me.Y)
		if upRect.Contains(me.X, me.Y) {
			s.hoveredBtn = 1
		} else if downRect.Contains(me.X, me.Y) {
			s.hoveredBtn = -1
		} else {
			s.hoveredBtn = 0
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			s.focused = true
			if app := QApp(); app != nil {
				app.setFocusedInput(s)
			}
			if !s.ReadOnly && upRect.Contains(be.X, be.Y) {
				s.commitEditText()
				s.pressedBtn = 1
				s.pressStartTick = sdl.Ticks()
				s.lastRepeatTick = s.pressStartTick
				s.StepUp()
				return true
			}
			if !s.ReadOnly && downRect.Contains(be.X, be.Y) {
				s.commitEditText()
				s.pressedBtn = -1
				s.pressStartTick = sdl.Ticks()
				s.lastRepeatTick = s.pressStartTick
				s.StepDown()
				return true
			}
			s.startEditing(be.WindowID)
			return true
		}

		if s.focused {
			s.commitEditText()
			s.focused = false
			if app := QApp(); app != nil {
				if app.focusedInput == s {
					app.focusedInput = nil
				}
				if app.focusedInput == nil {
					if win := app.WindowByID(be.WindowID); win != nil {
						win.StopTextInput()
					}
				}
			}
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && s.pressedBtn != 0 {
			s.pressedBtn = 0
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if !s.ReadOnly && (s.hovered || s.focused) {
			if we.Y > 0 {
				s.StepUp()
			} else if we.Y < 0 {
				s.StepDown()
			}
			return true
		}

	case sdl.EVENT_TEXT_INPUT:
		if !s.focused || s.ReadOnly {
			return false
		}
		te := event.TextInputEvent()
		if !s.editing {
			s.startEditing(te.WindowID)
			s.editRunes = nil
			s.editCursor = 0
		}
		for _, r := range te.Text {
			if (r >= '0' && r <= '9') || (r == '-' && s.Minimum < 0 && s.editCursor == 0 && !strings.ContainsRune(string(s.editRunes), '-')) {
				next := make([]rune, 0, len(s.editRunes)+1)
				next = append(next, s.editRunes[:s.editCursor]...)
				next = append(next, r)
				next = append(next, s.editRunes[s.editCursor:]...)
				s.editRunes = next
				s.editCursor++
			}
		}
		return true

	case sdl.EVENT_KEY_DOWN:
		if !s.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			if !s.ReadOnly {
				s.StepUp()
			}
			return true
		case sdl.K_DOWN:
			if !s.ReadOnly {
				s.StepDown()
			}
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER:
			s.commitEditText()
			return true
		case sdl.K_ESCAPE:
			s.editing = false
			return true
		case sdl.K_LEFT:
			if s.editing && s.editCursor > 0 {
				s.editCursor--
			}
			return true
		case sdl.K_RIGHT:
			if s.editing && s.editCursor < len(s.editRunes) {
				s.editCursor++
			}
			return true
		case sdl.K_BACKSPACE:
			if !s.ReadOnly {
				if !s.editing {
					s.startEditing(ke.WindowID)
				}
				if s.editCursor > 0 {
					s.editRunes = append(s.editRunes[:s.editCursor-1], s.editRunes[s.editCursor:]...)
					s.editCursor--
				}
			}
			return true
		case sdl.K_DELETE:
			if !s.ReadOnly && s.editing && s.editCursor < len(s.editRunes) {
				s.editRunes = append(s.editRunes[:s.editCursor], s.editRunes[s.editCursor+1:]...)
			}
			return true
		}
	}
	return false
}

func (s *QSpinBox) Draw(renderer *sdl.Renderer) {
	bounds := s.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	if s.Enabled && !s.ReadOnly && s.pressedBtn != 0 {
		now := sdl.Ticks()
		if now-s.pressStartTick >= 350 && now-s.lastRepeatTick >= 60 {
			s.lastRepeatTick = now
			if s.pressedBtn > 0 {
				s.SetValue(s.value + s.SingleStep)
			} else {
				s.SetValue(s.value - s.SingleStep)
			}
		}
	}

	palette := currentPalette()
	rect := &sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	bg := palette.surface
	if !s.Enabled {
		bg = palette.disabledSurface
	}
	if s.hasBackgroundColor {
		bg = s.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(rect)

	upRect, downRect := s.buttonRects(bounds)
	canStepUp := s.Enabled && !s.ReadOnly && s.value < s.Maximum
	canStepDown := s.Enabled && !s.ReadOnly && s.value > s.Minimum

	s.drawStepButton(renderer, upRect, true, canStepUp, s.hoveredBtn == 1, s.pressedBtn == 1, palette)
	s.drawStepButton(renderer, downRect, false, canStepDown, s.hoveredBtn == -1, s.pressedBtn == -1, palette)

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(upRect.X, bounds.Y+1, upRect.X, bounds.Y+bounds.H-2)
	renderer.RenderLine(upRect.X, downRect.Y, bounds.X+bounds.W-2, downRect.Y)

	if font := s.ResolveFont(); font != nil {
		const padX float32 = 8
		textAreaW := max(bounds.W-spinBoxButtonW-padX*2-2, 0)
		if textAreaW > 0 {
			prevClip, _ := renderer.ClipRect()
			renderer.SetClipRect(&sdl.Rect{
				X: int32(bounds.X + padX),
				Y: int32(bounds.Y + 2),
				W: int32(textAreaW),
				H: int32(max(bounds.H-4, 0)),
			})

			textColor := palette.text
			if !s.Enabled {
				textColor = palette.disabledText
			}
			if s.hasTextColor {
				textColor = s.textColor
			}

			fontH := float32(font.Height())
			textY := bounds.Y + (bounds.H-fontH)/2

			if s.editing && s.focused {
				rawStr := string(s.editRunes)
				RenderText(renderer, font, rawStr, bounds.X+padX, textY, textColor)
				if (sdl.Ticks()/500)%2 == 0 {
					preW, _ := MeasureText(font, string(s.editRunes[:s.editCursor]))
					cx := bounds.X + padX + preW
					renderer.SetDrawColor(palette.text.R, palette.text.G, palette.text.B, 255)
					renderer.RenderLine(cx, textY+2, cx, textY+fontH-2)
				}
			} else {
				disp := fmt.Sprintf("%s%d%s", s.Prefix, s.value, s.Suffix)
				disp = ElideTextTTF(font, disp, textAreaW)
				tw, _ := MeasureText(font, disp)
				tx := max(bounds.X+padX, bounds.X+padX+textAreaW-tw)

				if s.focused && s.Enabled {
					renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
					renderer.RenderFillRect(&sdl.FRect{
						X: tx - 3,
						Y: textY,
						W: tw + 6,
						H: fontH,
					})
					textColor = selectionTextColor()
				}

				RenderText(renderer, font, disp, tx, textY, textColor)
			}
			restoreClip(renderer, prevClip)
		}
	}

	if s.focused && s.Enabled {
		renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
		renderer.RenderRect(rect)
		renderer.RenderRect(&sdl.FRect{X: bounds.X + 1, Y: bounds.Y + 1, W: bounds.W - 2, H: bounds.H - 2})
	} else if s.hovered && s.Enabled {
		renderer.SetDrawColor(palette.hoverBorder.R, palette.hoverBorder.G, palette.hoverBorder.B, palette.hoverBorder.A)
		renderer.RenderRect(rect)
	} else {
		renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
		renderer.RenderRect(rect)
	}
}

func (s *QSpinBox) drawStepButton(
	renderer *sdl.Renderer,
	r QRect,
	isUp, enabled, hovered, pressed bool,
	palette qThemePalette,
) {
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

	if enabled && !pressed && isUp && r.H > 2 {
		hl := palette.buttonHighlight
		renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
		renderer.RenderLine(r.X+1, r.Y, r.X+r.W-1, r.Y)
	}

	renderer.SetDrawColor(arrowCol.R, arrowCol.G, arrowCol.B, arrowCol.A)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	if isUp {
		for dy := float32(-2); dy <= 2; dy += 1 {
			halfW := dy + 2.2
			renderer.RenderLine(cx-halfW, cy+dy, cx+halfW, cy+dy)
		}
	} else {
		for dy := float32(-2); dy <= 2; dy += 1 {
			halfW := 2.2 - dy
			renderer.RenderLine(cx-halfW, cy+dy, cx+halfW, cy+dy)
		}
	}
}

func (s *QSpinBox) SizeHint() (float32, float32) {
	font := s.ResolveFont()
	h := float32(32)
	textW := float32(48)
	if font != nil {
		h = max(float32(font.Height())+12, 28)
		minStr := fmt.Sprintf("%s%d%s", s.Prefix, s.Minimum, s.Suffix)
		maxStr := fmt.Sprintf("%s%d%s", s.Prefix, s.Maximum, s.Suffix)
		w1, _ := MeasureText(font, minStr)
		w2, _ := MeasureText(font, maxStr)
		textW = max(max(w1, w2), 40)
	}
	return max(textW+spinBoxButtonW+20, 84), h
}
