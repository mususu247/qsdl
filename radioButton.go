package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QRadioButton は排他的な選択肢を選ぶラジオボタンです。
type QRadioButton struct {
	QBaseWidget
	Text    string
	Checked bool
	Enabled bool

	hovered bool
	pressed bool
	focused bool
	group   *QButtonGroup

	Toggled QSignal[bool]
	Clicked QSignal[bool]
}

func NewQRadioButton(text string) *QRadioButton {
	return &QRadioButton{
		Text:    text,
		Enabled: true,
	}
}

func (b *QRadioButton) SetText(text string) {
	b.Text = text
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

	// 1. ホバー・フォーカス時の外側リングハイライト
	if b.Enabled && (b.hovered || b.focused) {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		ringCol := palette.accent
		ringCol.A = 45
		fillCircle(renderer, centerX, centerY, radius+3, ringCol)
		renderer.SetDrawBlendMode(prevMode)
	}

	// 2. 外枠円と内側ディスクの描画（重ね塗りで滑らかな円リングを作る）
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
		// 選択時はアクセント色の円の中央に白いドットを配置
		dotColor := sdl.Color{R: 255, G: 255, B: 255, A: 255}
		if !b.Enabled {
			dotColor = palette.disabledText
		}
		dotRadius := max(radius*0.42, 2.5)
		fillCircle(renderer, centerX, centerY, dotRadius, dotColor)
	}

	// 3. ラベルテキスト描画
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

// QButtonGroup はラジオボタンを排他的にグループ化します。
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

// AddButton はIDを指定せずにラジオボタンをグループへ追加します（自動採番IDが割り当てられます）。
func (g *QButtonGroup) AddButton(button *QRadioButton) {
	nextID := -2 - len(g.entries)
	g.AddButtonWithID(button, nextID)
}

// AddButtonWithID は指定したIDと紐づけてラジオボタンをグループへ追加します。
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

// RemoveButton はグループからラジオボタンを解除します。
func (g *QButtonGroup) RemoveButton(button *QRadioButton) {
	for i, entry := range g.entries {
		if entry.button == button {
			g.entries = append(g.entries[:i], g.entries[i+1:]...)
			button.group = nil
			return
		}
	}
}

// Buttons はグループ内の全ラジオボタンを返します。
func (g *QButtonGroup) Buttons() []*QRadioButton {
	res := make([]*QRadioButton, len(g.entries))
	for i, entry := range g.entries {
		res[i] = entry.button
	}
	return res
}

// Button は指定したIDに紐づくラジオボタンを返します。
func (g *QButtonGroup) Button(id int) *QRadioButton {
	for _, entry := range g.entries {
		if entry.id == id {
			return entry.button
		}
	}
	return nil
}

// Id は指定したラジオボタンのIDを返します（未登録の場合は -1）。
func (g *QButtonGroup) Id(button *QRadioButton) int {
	for _, entry := range g.entries {
		if entry.button == button {
			return entry.id
		}
	}
	return -1
}

// CheckedButton は現在選択されているラジオボタンを返します。
func (g *QButtonGroup) CheckedButton() *QRadioButton {
	for _, entry := range g.entries {
		if entry.button.Checked {
			return entry.button
		}
	}
	return nil
}

// CheckedId は現在選択されているラジオボタンのIDを返します（未選択の場合は -1）。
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
