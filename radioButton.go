package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

type QRadioButton struct {
	QBaseWidget
	Text    string
	Checked bool
	Enabled bool

	hovered       bool
	pressed       bool
	focused       bool
	group         *QButtonGroup
	AutoExclusive bool

	Toggled QSignal[bool]
	Clicked QSignal[bool]
}

func NewQRadioButton(text string) *QRadioButton {
	return &QRadioButton{
		Text:    text,
		Enabled: true,
	}
}

func (r *QRadioButton) SetText(text string)          { r.Text = text }
func (r *QRadioButton) IsChecked() bool              { return r.Checked }
func (r *QRadioButton) SetAutoExclusive(enable bool) { r.AutoExclusive = enable }

func (r *QRadioButton) SizeHint() (float32, float32) {
	font := r.ResolveFont()
	h := float32(28)
	tw := float32(80)
	if font != nil {
		h = max(float32(font.Height())+10, 26)
		tw, _ = MeasureText(font, r.Text)
	}
	return 18 + 8 + tw + 12, h
}

func (b *QRadioButton) SetEnabled(enabled bool) {
	b.Enabled = enabled
	if !enabled {
		b.hovered = false
		b.pressed = false
		b.focused = false
	}
}

func (b *QRadioButton) SetChecked(checked bool) {
	if b.group != nil {
		b.group.setChecked(b, checked)
		return
	}
	b.setChecked(checked)
}

func (b *QRadioButton) setChecked(checked bool) {
	if b.Checked == checked {
		return
	}
	b.Checked = checked
	b.Toggled.Emit(checked)
}

func (b *QRadioButton) click() {
	if !b.Checked {
		b.SetChecked(true)
	}
	b.Clicked.Emit(b.Checked)
	if b.group != nil {
		b.group.notifyClicked(b)
	}
}

func (b *QRadioButton) HandleEvent(event *sdl.Event) bool {
	if !b.Enabled {
		return false
	}

	bounds := b.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		b.hovered = bounds.Contains(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if bounds.Contains(be.X, be.Y) {
				b.focused = true
				b.pressed = true
				return true
			}
			b.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && b.pressed {
			b.pressed = false
			if bounds.Contains(be.X, be.Y) {
				b.click()
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !b.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_SPACE:
			b.click()
			return true
		case sdl.K_UP, sdl.K_LEFT:
			if b.group != nil {
				b.group.selectRelative(b, -1)
				return true
			}
		case sdl.K_DOWN, sdl.K_RIGHT:
			if b.group != nil {
				b.group.selectRelative(b, 1)
				return true
			}
		}
	}
	return false
}

func (b *QRadioButton) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	palette := currentPalette()
	if b.hasBackgroundColor {
		color := b.backgroundColor
		renderer.SetDrawColor(color.R, color.G, color.B, color.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	const indicatorSize float32 = 18
	radius := min(indicatorSize/2, max(bounds.H/2-2, 0))
	if radius <= 2 || bounds.W < indicatorSize+6 {
		return
	}
	centerX := bounds.X + 4 + radius
	centerY := bounds.Y + bounds.H/2

	if b.Enabled && (b.hovered || b.focused) {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		ringCol := palette.accent
		ringCol.A = 45
		fillCircle(renderer, centerX, centerY, radius+3, ringCol)
		renderer.SetDrawBlendMode(prevMode)
	}

	outerColor := palette.buttonBorder
	innerColor := palette.surface
	if !b.Enabled {
		outerColor = palette.border
		innerColor = palette.disabledSurface
	} else if b.Checked {
		outerColor = palette.accent
		innerColor = palette.accent
		if b.pressed {
			outerColor = palette.imeText
			innerColor = palette.imeText
		}
	} else if b.pressed {
		outerColor = palette.accent
		innerColor = palette.buttonPressed
	} else if b.hovered {
		outerColor = palette.accent
		innerColor = palette.buttonHover
	}

	fillCircle(renderer, centerX, centerY, radius, outerColor)
	if !b.Checked {
		fillCircle(renderer, centerX, centerY, max(radius-1.5, 0), innerColor)
	} else {
		dotColor := sdl.Color{R: 255, G: 255, B: 255, A: 255}
		if !b.Enabled {
			dotColor = palette.disabledText
		}
		dotRadius := max(radius*0.42, 2.5)
		fillCircle(renderer, centerX, centerY, dotRadius, dotColor)
	}

	if b.Text == "" {
		return
	}
	font := b.ResolveFont()
	if font == nil {
		return
	}

	textX := bounds.X + 4 + radius*2 + 10
	textW := bounds.X + bounds.W - textX - 4
	if textW <= 0 {
		return
	}
	displayText := ElideTextTTF(font, b.Text, textW)
	_, textH := MeasureText(font, displayText)
	textY := bounds.Y + (bounds.H-textH)/2

	textColor := palette.text
	if !b.Enabled {
		textColor = palette.disabledText
	}
	if b.hasTextColor {
		textColor = b.textColor
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(textX),
		Y: int32(bounds.Y),
		W: int32(textW),
		H: int32(bounds.H),
	})
	RenderText(renderer, font, displayText, textX, textY, textColor)
	restoreClip(renderer, prevClip)
}

type qButtonEntry struct {
	button *QRadioButton
	id     int
}

type QButtonGroup struct {
	entries   []qButtonEntry
	Exclusive bool

	ButtonClicked QSignal[*QRadioButton]
	IdClicked     QSignal[int]
	ButtonToggled QSignal[*QRadioButton]
}

func NewQButtonGroup() *QButtonGroup {
	return &QButtonGroup{
		Exclusive: true,
	}
}

func (g *QButtonGroup) AddButton(button *QRadioButton) {
	nextID := -2 - len(g.entries)
	g.AddButtonWithID(button, nextID)
}

func (g *QButtonGroup) AddButtonWithID(button *QRadioButton, id int) {
	if button == nil {
		panic("radio button must not be nil")
	}
	for i, entry := range g.entries {
		if entry.button == button {
			g.entries[i].id = id
			return
		}
	}
	if button.group != nil {
		button.group.RemoveButton(button)
	}
	button.group = g
	g.entries = append(g.entries, qButtonEntry{button: button, id: id})
	if button.Checked && g.Exclusive {
		g.setChecked(button, true)
	}
}

func (g *QButtonGroup) RemoveButton(button *QRadioButton) {
	for i, entry := range g.entries {
		if entry.button == button {
			g.entries = append(g.entries[:i], g.entries[i+1:]...)
			button.group = nil
			return
		}
	}
}

func (g *QButtonGroup) Buttons() []*QRadioButton {
	res := make([]*QRadioButton, len(g.entries))
	for i, entry := range g.entries {
		res[i] = entry.button
	}
	return res
}

func (g *QButtonGroup) Button(id int) *QRadioButton {
	for _, entry := range g.entries {
		if entry.id == id {
			return entry.button
		}
	}
	return nil
}

func (g *QButtonGroup) Id(button *QRadioButton) int {
	for _, entry := range g.entries {
		if entry.button == button {
			return entry.id
		}
	}
	return -1
}

func (g *QButtonGroup) CheckedButton() *QRadioButton {
	for _, entry := range g.entries {
		if entry.button.Checked {
			return entry.button
		}
	}
	return nil
}

func (g *QButtonGroup) CheckedId() int {
	for _, entry := range g.entries {
		if entry.button.Checked {
			return entry.id
		}
	}
	return -1
}

func (g *QButtonGroup) setChecked(selected *QRadioButton, checked bool) {
	if !g.Exclusive || !checked {
		prev := selected.Checked
		selected.setChecked(checked)
		if prev != selected.Checked {
			g.ButtonToggled.Emit(selected)
		}
		return
	}

	type stateChange struct {
		button  *QRadioButton
		checked bool
	}
	var changes []stateChange
	for _, entry := range g.entries {
		btn := entry.button
		next := btn == selected
		if btn.Checked != next {
			btn.Checked = next
			changes = append(changes, stateChange{button: btn, checked: next})
		}
	}
	for _, change := range changes {
		change.button.Toggled.Emit(change.checked)
		g.ButtonToggled.Emit(change.button)
	}
}

func (g *QButtonGroup) notifyClicked(button *QRadioButton) {
	g.ButtonClicked.Emit(button)
	if id := g.Id(button); id != -1 {
		g.IdClicked.Emit(id)
	}
}

func (g *QButtonGroup) selectRelative(current *QRadioButton, step int) {
	n := len(g.entries)
	if n <= 1 {
		return
	}
	curIdx := -1
	for i, entry := range g.entries {
		if entry.button == current {
			curIdx = i
			break
		}
	}
	if curIdx < 0 {
		return
	}
	for offset := 1; offset <= n; offset++ {
		nextIdx := (curIdx + step*offset + n) % n
		nextBtn := g.entries[nextIdx].button
		if nextBtn.Enabled {
			current.focused = false
			nextBtn.focused = true
			nextBtn.click()
			return
		}
	}
}
