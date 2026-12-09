package qsdl

import (
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

const (
	menuBarItemPaddingX float32 = 14
	menuItemHeight      float32 = 28
	menuSeparatorHeight float32 = 11
	menuPaddingY        float32 = 6
	menuMinWidth        float32 = 160
)

type QAction struct {
	Text      string
	Shortcut  string
	Enabled   bool
	Visible   bool
	Checkable bool
	Checked   bool
	Triggered QSignal[bool]
	Toggled   QSignal[bool]

	separator bool
	subMenu   *QMenu
}

func NewQAction(text string) *QAction {
	return &QAction{Text: text, Enabled: true, Visible: true}
}

func (a *QAction) SetText(text string)         { a.Text = text }
func (a *QAction) SetShortcut(shortcut string) { a.Shortcut = shortcut }
func (a *QAction) SetEnabled(enabled bool)     { a.Enabled = enabled }
func (a *QAction) SetVisible(visible bool)     { a.Visible = visible }
func (a *QAction) Menu() *QMenu                { return a.subMenu }

func (a *QAction) SetMenu(menu *QMenu) {
	if a == nil {
		return
	}
	a.subMenu = menu
	if menu != nil && a.Text == "" {
		a.Text = menu.Title
	}
}

func (a *QAction) SetCheckable(checkable bool) {
	if a == nil {
		return
	}
	a.Checkable = checkable
	if !checkable && a.Checked {
		a.Checked = false
		a.Toggled.Emit(false)
	}
}

func (a *QAction) SetChecked(checked bool) {
	if a == nil || !a.Checkable || a.Checked == checked {
		return
	}
	a.Checked = checked
	a.Toggled.Emit(checked)
}

func (a *QAction) Trigger() {
	if a != nil && a.Enabled && !a.separator && a.subMenu == nil {
		if a.Checkable {
			a.SetChecked(!a.Checked)
		}
		a.Triggered.Emit(a.Checked)
	}
}

func (a *QAction) matchesShortcut(ke *sdl.KeyboardEvent) bool {
	if a == nil || !a.Enabled || a.separator || a.subMenu != nil || a.Shortcut == "" {
		return false
	}
	parts := strings.Split(a.Shortcut, "+")
	var reqCtrl, reqShift, reqAlt bool
	var keyToken string

	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		switch strings.ToLower(p) {
		case "ctrl", "control":
			reqCtrl = true
		case "shift":
			reqShift = true
		case "alt":
			reqAlt = true
		default:
			keyToken = p
		}
	}
	if keyToken == "" {
		return false
	}

	hasCtrl := (ke.Mod & sdl.KMOD_CTRL) != 0
	hasShift := (ke.Mod & sdl.KMOD_SHIFT) != 0
	hasAlt := (ke.Mod & sdl.KMOD_ALT) != 0
	if reqCtrl != hasCtrl || reqShift != hasShift || reqAlt != hasAlt {
		return false
	}

	targetKey, ok := parseKeyToken(keyToken)
	return ok && ke.Key == targetKey
}

func parseKeyToken(token string) (sdl.Keycode, bool) {
	t := strings.ToUpper(strings.TrimSpace(token))
	if len(t) == 1 {
		r := rune(t[0])
		if r >= 'A' && r <= 'Z' {
			return sdl.Keycode('a' + (r - 'A')), true
		}
		if r >= '0' && r <= '9' {
			return sdl.Keycode(r), true
		}
	}
	switch t {
	case "F1":
		return sdl.K_F1, true
	case "F2":
		return sdl.K_F2, true
	case "F3":
		return sdl.K_F3, true
	case "F4":
		return sdl.K_F4, true
	case "F5":
		return sdl.K_F5, true
	case "F6":
		return sdl.K_F6, true
	case "F7":
		return sdl.K_F7, true
	case "F8":
		return sdl.K_F8, true
	case "F9":
		return sdl.K_F9, true
	case "F10":
		return sdl.K_F10, true
	case "F11":
		return sdl.K_F11, true
	case "F12":
		return sdl.K_F12, true
	case "ENTER", "RETURN":
		return sdl.K_RETURN, true
	case "ESC", "ESCAPE":
		return sdl.K_ESCAPE, true
	case "TAB":
		return sdl.K_TAB, true
	case "SPACE":
		return sdl.K_SPACE, true
	case "DELETE", "DEL":
		return sdl.K_DELETE, true
	case "BACKSPACE":
		return sdl.K_BACKSPACE, true
	}
	return 0, false
}

type QMenu struct {
	QBaseWidget
	Title string

	actions       []*QAction
	visible       bool
	hoveredAction int
	pressedAction int
	openSubMenu   *QMenu
	windowBounds  QRect
}

func NewQMenu(title string) *QMenu {
	return &QMenu{
		Title:         title,
		hoveredAction: -1,
		pressedAction: -1,
	}
}

func (m *QMenu) AddAction(text string) *QAction {
	action := NewQAction(text)
	m.actions = append(m.actions, action)
	return action
}

func (m *QMenu) AddActionObject(action *QAction) *QAction {
	if action == nil {
		return nil
	}
	m.actions = append(m.actions, action)
	return action
}

func (m *QMenu) AddMenu(title string) *QMenu {
	sub := NewQMenu(title)
	action := &QAction{
		Text:    title,
		Enabled: true,
		Visible: true,
		subMenu: sub,
	}
	m.actions = append(m.actions, action)
	return sub
}

func (m *QMenu) AddMenuObject(sub *QMenu) *QAction {
	if sub == nil {
		return nil
	}
	action := &QAction{
		Text:    sub.Title,
		Enabled: true,
		Visible: true,
		subMenu: sub,
	}
	m.actions = append(m.actions, action)
	return action
}

func (m *QMenu) AddSeparator() {
	m.actions = append(m.actions, &QAction{Visible: true, separator: true})
}

func (m *QMenu) InsertMenu(before *QAction, sub *QMenu) *QAction {
	if sub == nil {
		return nil
	}
	action := &QAction{
		Text:    sub.Title,
		Enabled: true,
		Visible: true,
		subMenu: sub,
	}
	if before != nil {
		for i, a := range m.actions {
			if a == before {
				m.actions = append(m.actions[:i], append([]*QAction{action}, m.actions[i:]...)...)
				return action
			}
		}
	}
	m.actions = append(m.actions, action)
	return action
}

func (m *QMenu) PopupAt(x, y float32, windowBounds QRect) {
	m.closeSubMenu()
	m.windowBounds = windowBounds
	font := m.ResolveFont()
	w, h := m.popupSize(font)

	px, py := x, y
	if windowBounds.W > 0 && px+w > windowBounds.X+windowBounds.W {
		px = max(windowBounds.X, windowBounds.X+windowBounds.W-w)
	}
	if windowBounds.H > 0 && py+h > windowBounds.Y+windowBounds.H {
		py = max(windowBounds.Y, windowBounds.Y+windowBounds.H-h)
	}

	m.SetBounds(QRect{X: px, Y: py, W: w, H: h})
	m.hoveredAction = -1
	m.pressedAction = -1
	m.visible = true
}

func (m *QMenu) closeAll() {
	m.closeSubMenu()
	m.visible = false
	m.hoveredAction = -1
	m.pressedAction = -1
}

func (m *QMenu) closeSubMenu() {
	if m.openSubMenu != nil {
		m.openSubMenu.closeAll()
		m.openSubMenu = nil
	}
}

func (m *QMenu) triggerShortcut(ke *sdl.KeyboardEvent) bool {
	for _, action := range m.actions {
		if action.subMenu != nil && action.Enabled && action.Visible {
			if action.subMenu.triggerShortcut(ke) {
				return true
			}
		}
		if action.matchesShortcut(ke) {
			action.Trigger()
			return true
		}
	}
	return false
}

func (m *QMenu) actionHeight(action *QAction) float32 {
	if !action.Visible {
		return 0
	}
	if action.separator {
		return menuSeparatorHeight
	}
	return menuItemHeight
}

func (m *QMenu) actionBounds(index int) QRect {
	bounds := m.GetBounds()
	y := bounds.Y + menuPaddingY
	for i := 0; i < index; i++ {
		y += m.actionHeight(m.actions[i])
	}
	return QRect{X: bounds.X + 1, Y: y, W: bounds.W - 2, H: m.actionHeight(m.actions[index])}
}

func (m *QMenu) actionIndexAt(x, y float32) int {
	bounds := m.GetBounds()
	if !bounds.Contains(x, y) {
		return -1
	}
	for i, action := range m.actions {
		if action.Visible && !action.separator && action.Enabled && m.actionBounds(i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func (m *QMenu) popupSize(font *ttf.Font) (width, height float32) {
	width = menuMinWidth
	height = menuPaddingY * 2
	for _, action := range m.actions {
		if !action.Visible {
			continue
		}
		height += m.actionHeight(action)
		if action.separator {
			continue
		}
		textWidth, _ := MeasureText(font, action.Text)
		if font == nil {
			textWidth = float32(len([]rune(action.Text))) * 8
		}
		extraWidth := float32(52)
		if action.subMenu != nil {
			extraWidth += 20
		} else if action.Shortcut != "" {
			scWidth, _ := MeasureText(font, action.Shortcut)
			if font == nil {
				scWidth = float32(len([]rune(action.Shortcut))) * 8
			}
			extraWidth += scWidth + 24
		}
		width = max(width, textWidth+extraWidth)
	}
	return width, height
}

func (m *QMenu) openActionSubMenu(index int) {
	if index < 0 || index >= len(m.actions) {
		m.closeSubMenu()
		return
	}
	action := m.actions[index]
	if action.subMenu == nil || !action.Enabled || !action.Visible {
		m.closeSubMenu()
		return
	}
	if m.openSubMenu == action.subMenu && action.subMenu.visible {
		return
	}
	m.closeSubMenu()

	bounds := m.GetBounds()
	itemBounds := m.actionBounds(index)
	sub := action.subMenu
	subW, _ := sub.popupSize(sub.ResolveFont())

	sx := bounds.X + bounds.W - 2
	if m.windowBounds.W > 0 && sx+subW > m.windowBounds.X+m.windowBounds.W {
		sx = max(m.windowBounds.X, bounds.X-subW+2)
	}
	sub.PopupAt(sx, itemBounds.Y-menuPaddingY, m.windowBounds)
	m.openSubMenu = sub
}

func (m *QMenu) containsRecursive(x, y float32) bool {
	if !m.visible {
		return false
	}
	if m.GetBounds().Contains(x, y) {
		return true
	}
	if m.openSubMenu != nil {
		return m.openSubMenu.containsRecursive(x, y)
	}
	return false
}

func (m *QMenu) Draw(renderer *sdl.Renderer) {
	if !m.visible {
		return
	}
	bounds := m.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	palette := currentPalette()
	background := palette.menu
	if m.hasBackgroundColor {
		background = m.backgroundColor
	}

	drawMenuShadow(renderer, bounds)

	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, palette.menuBorder.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	renderer.SetDrawColor(palette.buttonHighlight.R, palette.buttonHighlight.G, palette.buttonHighlight.B, palette.buttonHighlight.A)
	renderer.RenderLine(bounds.X+1, bounds.Y+1, bounds.X+bounds.W-2, bounds.Y+1)

	font := m.ResolveFont()
	if font != nil {
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(bounds.X + 1),
			Y: int32(bounds.Y + 1),
			W: int32(bounds.W - 2),
			H: int32(bounds.H - 2),
		})

		for i, action := range m.actions {
			if !action.Visible {
				continue
			}
			itemBounds := m.actionBounds(i)

			if action.separator {
				y := itemBounds.Y + itemBounds.H/2
				renderer.SetDrawColor(palette.menuSeparator.R, palette.menuSeparator.G, palette.menuSeparator.B, palette.menuSeparator.A)
				renderer.RenderLine(itemBounds.X+10, y, itemBounds.X+itemBounds.W-10, y)
				continue
			}

			isSubOpen := action.subMenu != nil && m.openSubMenu == action.subMenu
			if i == m.hoveredAction || isSubOpen {
				hiRect := sdl.FRect{
					X: itemBounds.X + 4,
					Y: itemBounds.Y + 1,
					W: max(itemBounds.W-8, 0),
					H: max(itemBounds.H-2, 0),
				}
				drawSoftRoundedRect(renderer, hiRect, palette.menuHover, palette.accent)
			}

			textColor := palette.text
			if !action.Enabled {
				textColor = palette.disabledText
			}
			if m.hasTextColor {
				textColor = m.textColor
			}

			if action.Checkable && action.Checked {
				checkColor := palette.accent
				if !action.Enabled {
					checkColor = palette.disabledText
				}
				cx := itemBounds.X + 12
				cy := itemBounds.Y + itemBounds.H/2
				renderer.SetDrawColor(checkColor.R, checkColor.G, checkColor.B, checkColor.A)
				renderer.RenderLine(cx, cy, cx+4, cy+4)
				renderer.RenderLine(cx+1, cy, cx+5, cy+4)
				renderer.RenderLine(cx+4, cy+4, cx+11, cy-5)
				renderer.RenderLine(cx+5, cy+4, cx+12, cy-5)
			}

			_, textHeight := MeasureText(font, action.Text)
			textY := itemBounds.Y + (itemBounds.H-textHeight)/2
			RenderText(renderer, font, action.Text, itemBounds.X+32, textY, textColor)

			if action.subMenu != nil {
				ax := itemBounds.X + itemBounds.W - 16
				ay := itemBounds.Y + itemBounds.H/2
				renderer.SetDrawColor(textColor.R, textColor.G, textColor.B, textColor.A)
				renderer.RenderLine(ax, ay-4, ax+4, ay)
				renderer.RenderLine(ax+4, ay, ax, ay+4)
				renderer.RenderLine(ax, ay-4, ax, ay+4)
			} else if action.Shortcut != "" {
				scW, scH := MeasureText(font, action.Shortcut)
				scColor := palette.placeholder
				if !action.Enabled {
					scColor = palette.disabledText
				}
				scX := itemBounds.X + itemBounds.W - 14 - scW
				scY := itemBounds.Y + (itemBounds.H-scH)/2
				RenderText(renderer, font, action.Shortcut, scX, scY, scColor)
			}
		}
		restoreClip(renderer, prevClip)
	}

	if m.openSubMenu != nil && m.openSubMenu.visible {
		m.openSubMenu.Draw(renderer)
	}
}

func (m *QMenu) HandleEvent(event *sdl.Event) bool {
	if !m.visible {
		return false
	}

	if m.openSubMenu != nil && m.openSubMenu.visible {
		if m.openSubMenu.HandleEvent(event) {
			if !m.openSubMenu.visible {
				m.closeAll()
			}
			return true
		}
	}

	bounds := m.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		if m.openSubMenu != nil && m.openSubMenu.containsRecursive(me.X, me.Y) {
			return true
		}
		if bounds.Contains(me.X, me.Y) {
			idx := m.actionIndexAt(me.X, me.Y)
			m.hoveredAction = idx
			m.openActionSubMenu(idx)
			return true
		}
		m.hoveredAction = -1
		return m.containsRecursive(me.X, me.Y)

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && bounds.Contains(be.X, be.Y) {
			idx := m.actionIndexAt(be.X, be.Y)
			if idx >= 0 && m.actions[idx].subMenu != nil {
				m.hoveredAction = idx
				m.openActionSubMenu(idx)
			} else {
				m.pressedAction = idx
			}
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && m.pressedAction >= 0 {
			actionIndex := m.pressedAction
			m.pressedAction = -1
			if bounds.Contains(be.X, be.Y) && m.actionIndexAt(be.X, be.Y) == actionIndex {
				m.actions[actionIndex].Trigger()
				m.closeAll()
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			m.selectAction(-1)
			return true
		case sdl.K_DOWN:
			m.selectAction(1)
			return true
		case sdl.K_RIGHT:
			if m.hoveredAction >= 0 && m.actions[m.hoveredAction].subMenu != nil {
				m.openActionSubMenu(m.hoveredAction)
				if m.openSubMenu != nil {
					m.openSubMenu.selectAction(1)
				}
				return true
			}
		case sdl.K_LEFT:
			if m.openSubMenu != nil {
				m.closeSubMenu()
				return true
			}
		case sdl.K_RETURN, sdl.K_KP_ENTER, sdl.K_SPACE:
			if m.hoveredAction >= 0 {
				act := m.actions[m.hoveredAction]
				if act.subMenu != nil {
					m.openActionSubMenu(m.hoveredAction)
					if m.openSubMenu != nil {
						m.openSubMenu.selectAction(1)
					}
				} else {
					act.Trigger()
					m.closeAll()
				}
			}
			return true
		}
	}
	return false
}

func (m *QMenu) selectAction(direction int) {
	if len(m.actions) == 0 {
		return
	}

	index := m.hoveredAction
	if index < 0 {
		if direction > 0 {
			index = -1
		} else {
			index = 0
		}
	}

	for i := 0; i < len(m.actions); i++ {
		index = (index + direction + len(m.actions)) % len(m.actions)
		if m.actions[index].Visible && !m.actions[index].separator && m.actions[index].Enabled {
			m.hoveredAction = index
			return
		}
	}
	m.hoveredAction = -1
}

type QMenuBar struct {
	QBaseWidget
	menus        []*QMenu
	hoveredMenu  int
	activeMenu   int
	windowBounds QRect
}

func NewQMenuBar() *QMenuBar {
	return &QMenuBar{hoveredMenu: -1, activeMenu: -1}
}

func (b *QMenuBar) AddMenu(title string) *QMenu {
	menu := NewQMenu(title)
	b.menus = append(b.menus, menu)
	return menu
}

func (b *QMenuBar) AddMenuObject(menu *QMenu) *QMenu {
	if menu == nil {
		return nil
	}
	b.menus = append(b.menus, menu)
	return menu
}

func (b *QMenuBar) HandleShortcut(ke *sdl.KeyboardEvent) bool {
	for _, menu := range b.menus {
		if menu.triggerShortcut(ke) {
			return true
		}
	}
	return false
}

func (b *QMenuBar) menuTitleWidth(font *ttf.Font, title string) float32 {
	width, _ := MeasureText(font, title)
	if font == nil {
		width = float32(len([]rune(title))) * 8
	}
	return width + menuBarItemPaddingX*2
}

func (b *QMenuBar) menuTitleBounds(index int) QRect {
	bounds := b.GetBounds()
	font := b.ResolveFont()
	x := bounds.X + 4
	for i := 0; i < index; i++ {
		x += b.menuTitleWidth(font, b.menus[i].Title)
	}
	return QRect{
		X: x,
		Y: bounds.Y,
		W: b.menuTitleWidth(font, b.menus[index].Title),
		H: bounds.H,
	}
}

func (b *QMenuBar) menuIndexAt(x, y float32) int {
	for i := range b.menus {
		if b.menuTitleBounds(i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func (b *QMenuBar) openMenu(index int) {
	if index < 0 || index >= len(b.menus) {
		return
	}
	b.closeActiveMenu()
	menu := b.menus[index]
	font := menu.ResolveFont()
	width, height := menu.popupSize(font)
	titleBounds := b.menuTitleBounds(index)
	barBounds := b.GetBounds()
	x := titleBounds.X
	if x+width > barBounds.X+barBounds.W {
		x = barBounds.X + barBounds.W - width
	}
	if x < barBounds.X {
		x = barBounds.X
	}
	menu.windowBounds = b.windowBounds
	menu.SetBounds(QRect{
		X: x,
		Y: barBounds.Y + barBounds.H - 1,
		W: width,
		H: height,
	})
	menu.visible = true
	menu.hoveredAction = -1
	b.activeMenu = index
	b.hoveredMenu = index
}

func (b *QMenuBar) closeActiveMenu() {
	if b.activeMenu >= 0 && b.activeMenu < len(b.menus) {
		b.menus[b.activeMenu].closeAll()
	}
	b.activeMenu = -1
}

func (b *QMenuBar) switchActiveMenu(direction int) {
	if len(b.menus) == 0 {
		return
	}
	index := b.activeMenu
	if index < 0 {
		index = 0
	}
	index = (index + direction + len(b.menus)) % len(b.menus)
	b.openMenu(index)
}

func (b *QMenuBar) Draw(renderer *sdl.Renderer) {
	bounds := b.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	background := palette.menu
	if b.hasBackgroundColor {
		background = b.backgroundColor
	}
	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, palette.menuBorder.A)
	renderer.RenderLine(bounds.X, bounds.Y+bounds.H-1, bounds.X+bounds.W, bounds.Y+bounds.H-1)

	font := b.ResolveFont()
	if font == nil {
		return
	}
	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X),
		Y: int32(bounds.Y),
		W: int32(bounds.W),
		H: int32(bounds.H),
	})
	for i, menu := range b.menus {
		itemBounds := b.menuTitleBounds(i)
		isActive := i == b.activeMenu
		isHovered := i == b.hoveredMenu

		if isActive || isHovered {
			pillRect := sdl.FRect{
				X: itemBounds.X + 2,
				Y: itemBounds.Y + 3,
				W: max(itemBounds.W-4, 0),
				H: max(itemBounds.H-6, 0),
			}
			fillCol := palette.menuHover
			if isActive {
				fillCol = palette.buttonChecked
			}
			drawSoftRoundedRect(renderer, pillRect, fillCol, palette.accent)

			if isActive {
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
				renderer.RenderFillRect(&sdl.FRect{
					X: itemBounds.X + 6,
					Y: bounds.Y + bounds.H - 3,
					W: max(itemBounds.W-12, 0),
					H: 2,
				})
			}
		}

		_, textHeight := MeasureText(font, menu.Title)
		textY := bounds.Y + (bounds.H-textHeight)/2
		textColor := palette.text
		if b.hasTextColor {
			textColor = b.textColor
		}
		RenderText(renderer, font, menu.Title, itemBounds.X+menuBarItemPaddingX, textY, textColor)
	}
	restoreClip(renderer, prevClip)
}

func (b *QMenuBar) DrawPopup(renderer *sdl.Renderer) {
	if b.activeMenu >= 0 && b.activeMenu < len(b.menus) {
		b.menus[b.activeMenu].Draw(renderer)
	}
}

func (b *QMenuBar) HandleEvent(event *sdl.Event) bool {
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		titleIndex := b.menuIndexAt(me.X, me.Y)
		b.hoveredMenu = titleIndex
		if b.activeMenu >= 0 {
			if titleIndex >= 0 && titleIndex != b.activeMenu {
				b.openMenu(titleIndex)
				return true
			}
			return b.activeMenuWidget().HandleEvent(event)
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if titleIndex := b.menuIndexAt(be.X, be.Y); titleIndex >= 0 {
			if titleIndex == b.activeMenu {
				b.closeActiveMenu()
			} else {
				b.openMenu(titleIndex)
			}
			return true
		}
		if menu := b.activeMenuWidget(); menu != nil {
			if menu.containsRecursive(be.X, be.Y) {
				return menu.HandleEvent(event)
			}
			b.closeActiveMenu()
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if menu := b.activeMenuWidget(); menu != nil {
			handled := menu.HandleEvent(event)
			if !menu.visible {
				b.activeMenu = -1
			}
			return handled
		}

	case sdl.EVENT_KEY_DOWN:
		if b.activeMenu < 0 {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_ESCAPE:
			b.closeActiveMenu()
			return true
		case sdl.K_LEFT:
			b.switchActiveMenu(-1)
			return true
		case sdl.K_RIGHT:
			b.switchActiveMenu(1)
			return true
		default:
			menu := b.activeMenuWidget()
			handled := menu.HandleEvent(event)
			if !menu.visible {
				b.activeMenu = -1
			}
			return handled
		}
	}

	return false
}

func (b *QMenuBar) activeMenuWidget() *QMenu {
	if b.activeMenu < 0 || b.activeMenu >= len(b.menus) {
		return nil
	}
	return b.menus[b.activeMenu]
}

func drawMenuShadow(renderer *sdl.Renderer, bounds QRect) {
	prevMode, _ := renderer.DrawBlendMode()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	for i := 1; i <= 4; i++ {
		alpha := uint8(28 - i*5)
		offset := float32(i)
		renderer.SetDrawColor(0, 0, 0, alpha)
		renderer.RenderFillRect(&sdl.FRect{
			X: bounds.X + offset,
			Y: bounds.Y + offset,
			W: bounds.W,
			H: bounds.H,
		})
	}
	renderer.SetDrawBlendMode(prevMode)
}

func drawSoftRoundedRect(renderer *sdl.Renderer, r sdl.FRect, fill, border sdl.Color) {
	if r.W < 4 || r.H < 4 {
		renderer.SetDrawColor(fill.R, fill.G, fill.B, fill.A)
		renderer.RenderFillRect(&r)
		return
	}
	renderer.SetDrawColor(fill.R, fill.G, fill.B, fill.A)
	renderer.RenderFillRect(&sdl.FRect{X: r.X, Y: r.Y + 1, W: r.W, H: r.H - 2})
	renderer.RenderFillRect(&sdl.FRect{X: r.X + 1, Y: r.Y, W: r.W - 2, H: 1})
	renderer.RenderFillRect(&sdl.FRect{X: r.X + 1, Y: r.Y + r.H - 1, W: r.W - 2, H: 1})

	prevMode, _ := renderer.DrawBlendMode()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	renderer.SetDrawColor(border.R, border.G, border.B, 110)
	renderer.RenderLine(r.X+1, r.Y, r.X+r.W-2, r.Y)
	renderer.RenderLine(r.X+1, r.Y+r.H-1, r.X+r.W-2, r.Y+r.H-1)
	renderer.RenderLine(r.X, r.Y+1, r.X, r.Y+r.H-2)
	renderer.RenderLine(r.X+r.W-1, r.Y+1, r.X+r.W-1, r.Y+r.H-2)
	renderer.SetDrawBlendMode(prevMode)
}
