package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

const (
	menuBarItemPaddingX float32 = 12
	menuItemHeight      float32 = 24
	menuSeparatorHeight float32 = 9
	menuPaddingY        float32 = 4
	menuMinWidth        float32 = 120
)

// QAction は QMenu 内で実行できるアクションです。
type QAction struct {
	Text      string
	Enabled   bool
	Visible   bool
	Checkable bool
	Checked   bool
	Triggered QSignal[bool]
	Toggled   QSignal[bool]
	separator bool
}

func NewQAction(text string) *QAction {
	return &QAction{Text: text, Enabled: true, Visible: true}
}

func (a *QAction) SetText(text string) {
	a.Text = text
}

func (a *QAction) SetEnabled(enabled bool) {
	a.Enabled = enabled
}

func (a *QAction) SetVisible(visible bool) {
	a.Visible = visible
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
	if a != nil && a.Enabled && !a.separator {
		if a.Checkable {
			a.SetChecked(!a.Checked)
		}
		a.Triggered.Emit(a.Checked)
	}
}

// QMenu はメニューバーから開くポップアップメニューです。
type QMenu struct {
	QBaseWidget
	Title string

	actions       []*QAction
	visible       bool
	hoveredAction int
	pressedAction int
}

func NewQMenu(title string) *QMenu {
	return &QMenu{
		Title:         title,
		hoveredAction: -1,
		pressedAction: -1,
	}
}

// AddAction はテキストを持つアクションを追加して返します。
func (m *QMenu) AddAction(text string) *QAction {
	action := NewQAction(text)
	m.actions = append(m.actions, action)
	return action
}

// AddActionObject は既存のアクションを追加して返します。
func (m *QMenu) AddActionObject(action *QAction) *QAction {
	if action == nil {
		return nil
	}
	m.actions = append(m.actions, action)
	return action
}

// AddSeparator はメニューに区切り線を追加します。
func (m *QMenu) AddSeparator() {
	m.actions = append(m.actions, &QAction{Visible: true, separator: true})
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
		width = max(width, textWidth+40)
	}
	return width, height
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
	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, palette.menuBorder.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	font := m.ResolveFont()
	if font == nil {
		return
	}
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
			renderer.RenderLine(itemBounds.X+8, y, itemBounds.X+itemBounds.W-8, y)
			continue
		}
		if i == m.hoveredAction {
			renderer.SetDrawColor(palette.menuHover.R, palette.menuHover.G, palette.menuHover.B, palette.menuHover.A)
			renderer.RenderFillRect(&sdl.FRect{X: itemBounds.X, Y: itemBounds.Y, W: itemBounds.W, H: itemBounds.H})
		}
		textColor := palette.text
		if !action.Enabled {
			textColor = palette.disabledText
		}
		if m.hasTextColor {
			textColor = m.textColor
		}
		if action.Checkable && action.Checked {
			renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, palette.accent.A)
			renderer.RenderLine(itemBounds.X+10, itemBounds.Y+12, itemBounds.X+14, itemBounds.Y+16)
			renderer.RenderLine(itemBounds.X+14, itemBounds.Y+16, itemBounds.X+20, itemBounds.Y+8)
		}
		_, textHeight := MeasureText(font, action.Text)
		textY := itemBounds.Y + (itemBounds.H-textHeight)/2
		RenderText(renderer, font, action.Text, itemBounds.X+30, textY, textColor)
	}
	restoreClip(renderer, prevClip)
}

func (m *QMenu) HandleEvent(event *sdl.Event) bool {
	if !m.visible {
		return false
	}
	bounds := m.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		m.hoveredAction = m.actionIndexAt(me.X, me.Y)
		return bounds.Contains(me.X, me.Y)

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && bounds.Contains(be.X, be.Y) {
			m.pressedAction = m.actionIndexAt(be.X, be.Y)
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && m.pressedAction >= 0 {
			actionIndex := m.pressedAction
			m.pressedAction = -1
			if bounds.Contains(be.X, be.Y) && m.actionIndexAt(be.X, be.Y) == actionIndex {
				m.actions[actionIndex].Trigger()
				m.visible = false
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
		case sdl.K_RETURN, sdl.K_KP_ENTER, sdl.K_SPACE:
			if m.hoveredAction >= 0 {
				m.actions[m.hoveredAction].Trigger()
				m.visible = false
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

// QMenuBar はウィンドウ上端に配置するメニューバーです。
type QMenuBar struct {
	QBaseWidget
	menus       []*QMenu
	hoveredMenu int
	activeMenu  int
}

func NewQMenuBar() *QMenuBar {
	return &QMenuBar{hoveredMenu: -1, activeMenu: -1}
}

// AddMenu はタイトル付きのメニューを追加して返します。
func (b *QMenuBar) AddMenu(title string) *QMenu {
	menu := NewQMenu(title)
	b.menus = append(b.menus, menu)
	return menu
}

// AddMenuObject は既存のメニューを追加して返します。
func (b *QMenuBar) AddMenuObject(menu *QMenu) *QMenu {
	if menu == nil {
		return nil
	}
	b.menus = append(b.menus, menu)
	return menu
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
	x := bounds.X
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
	menu.SetBounds(QRect{
		X: x,
		Y: barBounds.Y + barBounds.H,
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
		b.menus[b.activeMenu].visible = false
		b.menus[b.activeMenu].pressedAction = -1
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
		if i == b.hoveredMenu || i == b.activeMenu {
			renderer.SetDrawColor(palette.menuHover.R, palette.menuHover.G, palette.menuHover.B, palette.menuHover.A)
			renderer.RenderFillRect(&sdl.FRect{X: itemBounds.X, Y: itemBounds.Y + 1, W: itemBounds.W, H: itemBounds.H - 2})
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
			if menu.GetBounds().Contains(be.X, be.Y) {
				return menu.HandleEvent(event)
			}
			b.closeActiveMenu()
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
