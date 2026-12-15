package qsdl

import (
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
)

type QAction struct {
	objectName string
	Text       string
	Shortcut   string
	Enabled    bool
	Visible    bool
	Checkable  bool
	Checked    bool
	separator  bool
	subMenu    *QMenu

	Triggered QSignal[bool]
	Toggled   QSignal[bool]
}

func NewQAction(text string) *QAction {
	return &QAction{
		Text:    text,
		Enabled: true,
		Visible: true,
	}
}

func (a *QAction) SetObjectName(name string)   { a.objectName = name }
func (a *QAction) ObjectName() string          { return a.objectName }
func (a *QAction) SetText(text string)         { a.Text = text }
func (a *QAction) SetShortcut(shortcut string) { a.Shortcut = shortcut }
func (a *QAction) SetEnabled(enabled bool)     { a.Enabled = enabled }
func (a *QAction) SetVisible(visible bool)     { a.Visible = visible }
func (a *QAction) IsSeparator() bool           { return a.separator }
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
	a.Checkable = checkable
	if !checkable && a.Checked {
		a.Checked = false
		a.Toggled.Emit(false)
	}
}

func (a *QAction) SetChecked(checked bool) {
	if !a.Checkable || a.Checked == checked {
		return
	}
	a.Checked = checked
	a.Toggled.Emit(checked)
}

func (a *QAction) Trigger() {
	if !a.Enabled || a.separator {
		return
	}
	if a.Checkable {
		a.Checked = !a.Checked
		a.Toggled.Emit(a.Checked)
	}
	a.Triggered.Emit(a.Checked)
}

const (
	menuItemHeight float32 = 28
	menuSepHeight  float32 = 9
	menuPadY       float32 = 4
)

type QMenu struct {
	QBaseWidget
	Title string

	actions      []*QAction
	hoveredIndex int
	popupWin     *QPopupWindow
	openSubMenu  *QMenu
	ownerBar     *QMenuBar
	onClosed     func()
}

func NewQMenu(title string) *QMenu {
	return &QMenu{
		Title:        title,
		hoveredIndex: -1,
	}
}

func (m *QMenu) AddAction(text string) *QAction {
	act := NewQAction(text)
	m.actions = append(m.actions, act)
	return act
}

func (m *QMenu) AddActionObject(action *QAction) *QAction {
	if action != nil {
		m.actions = append(m.actions, action)
	}
	return action
}

func (m *QMenu) AddSeparator() *QAction {
	sep := &QAction{separator: true, Visible: true}
	m.actions = append(m.actions, sep)
	return sep
}

func (m *QMenu) AddMenu(title string) *QMenu {
	sub := NewQMenu(title)
	m.AddMenuObject(sub)
	return sub
}

func (m *QMenu) AddMenuObject(sub *QMenu) *QAction {
	if sub == nil {
		return nil
	}
	act := &QAction{
		Text:    sub.Title,
		Enabled: true,
		Visible: true,
		subMenu: sub,
	}
	m.actions = append(m.actions, act)
	return act
}

func (m *QMenu) InsertMenu(before *QAction, sub *QMenu) *QAction {
	if sub == nil {
		return nil
	}
	act := &QAction{
		Text:    sub.Title,
		Enabled: true,
		Visible: true,
		subMenu: sub,
	}
	if before != nil {
		for i, a := range m.actions {
			if a == before {
				m.actions = append(m.actions[:i], append([]*QAction{act}, m.actions[i:]...)...)
				return act
			}
		}
	}
	m.actions = append(m.actions, act)
	return act
}

func (m *QMenu) Clear() {
	m.Close()
	m.actions = nil
	m.hoveredIndex = -1
}

func (m *QMenu) Close() {
	if m.popupWin != nil {
		pw := m.popupWin
		m.popupWin = nil
		pw.Close()
	}
}

func (m *QMenu) calculateSize() (float32, float32) {
	font := m.ResolveFont()
	maxTextW := float32(90)
	maxShortcutW := float32(0)
	totalH := menuPadY * 2

	for _, act := range m.actions {
		if !act.Visible {
			continue
		}
		if act.separator {
			totalH += menuSepHeight
			continue
		}
		totalH += menuItemHeight
		tw := float32(len([]rune(act.Text))) * 8
		if font != nil {
			tw, _ = MeasureText(font, act.Text)
		}
		if tw > maxTextW {
			maxTextW = tw
		}
		if act.Shortcut != "" {
			sw := float32(len([]rune(act.Shortcut))) * 8
			if font != nil {
				sw, _ = MeasureText(font, act.Shortcut)
			}
			if sw > maxShortcutW {
				maxShortcutW = sw
			}
		}
	}

	w := 28 + maxTextW + 24
	if maxShortcutW > 0 {
		w += maxShortcutW + 16
	}
	return max(w, 140), max(totalH, 16)
}

func (m *QMenu) PopupRelativeTo(owner *QWindow, parentPopup *QPopupWindow, relX, relY int32) {
	if owner == nil {
		if app := QApp(); app != nil {
			owner = app.ActiveWindow()
		}
	}
	if owner == nil {
		return
	}

	m.Close()
	m.hoveredIndex = -1
	w, h := m.calculateSize()
	pw, err := NewQPopupWindow(owner, parentPopup, relX, relY, int32(w), int32(h), m)
	if err == nil {
		m.popupWin = pw
	}
}

func (m *QMenu) ExecAt(x, y float32) {
	m.PopupRelativeTo(nil, nil, int32(x), int32(y))
}

func (m *QMenu) itemRectAt(index int, localW float32) QRect {
	curY := menuPadY
	for i, act := range m.actions {
		if !act.Visible {
			continue
		}
		h := menuItemHeight
		if act.separator {
			h = menuSepHeight
		}
		if i == index {
			return QRect{X: 4, Y: curY, W: max(localW-8, 0), H: h}
		}
		curY += h
	}
	return QRect{}
}

func (m *QMenu) indexAt(px, py, localW float32) int {
	for i, act := range m.actions {
		if !act.Visible || act.separator {
			continue
		}
		if m.itemRectAt(i, localW).Contains(px, py) {
			return i
		}
	}
	return -1
}

func (m *QMenu) HandlePopupEvent(event *sdl.Event) bool {
	if m.popupWin == nil {
		return false
	}
	localW := float32(m.popupWin.width)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()

		if m.ownerBar != nil && m.popupWin.owner != nil && m.popupWin.owner.sdlWindow != nil {
			if px, py, err := m.popupWin.sdlWindow.Position(); err == nil {
				if wx, wy, err2 := m.popupWin.owner.sdlWindow.Position(); err2 == nil {
					winRelX := float32(px-wx) + me.X
					winRelY := float32(py-wy) + me.Y
					if m.ownerBar.switchMenuOnHover(winRelX, winRelY) {
						return true
					}
				}
			}
		}

		idx := m.indexAt(me.X, me.Y, localW)
		if idx != m.hoveredIndex {
			m.hoveredIndex = idx
			if m.openSubMenu != nil {
				m.openSubMenu.Close()
				m.openSubMenu = nil
			}
			if idx >= 0 {
				act := m.actions[idx]
				if act.Enabled && act.subMenu != nil && m.popupWin != nil {
					ir := m.itemRectAt(idx, localW)
					m.openSubMenu = act.subMenu
					act.subMenu.PopupRelativeTo(m.popupWin.owner, m.popupWin, int32(ir.X+ir.W+2), int32(ir.Y))
				}
			}
		}
		return true

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		idx := m.indexAt(be.X, be.Y, localW)
		if idx >= 0 {
			act := m.actions[idx]
			if act.Enabled && act.subMenu != nil && m.popupWin != nil {
				if m.openSubMenu != act.subMenu {
					if m.openSubMenu != nil {
						m.openSubMenu.Close()
					}
					ir := m.itemRectAt(idx, localW)
					m.openSubMenu = act.subMenu
					act.subMenu.PopupRelativeTo(m.popupWin.owner, m.popupWin, int32(ir.X+ir.W+2), int32(ir.Y))
				}
			}
		}
		return true

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		idx := m.indexAt(be.X, be.Y, localW)
		if idx >= 0 {
			act := m.actions[idx]
			if act.Enabled && !act.separator && act.subMenu == nil {
				if app := QApp(); app != nil {
					app.CloseAllPopups()
				}
				act.Trigger()
			}
		}
		return true

	case sdl.EVENT_KEY_DOWN:
		ke := event.KeyboardEvent()
		if ke.Key == sdl.K_ESCAPE {
			m.Close()
			return true
		}
	}
	return false
}

func (m *QMenu) DrawPopup(renderer *sdl.Renderer, localBounds QRect) {
	palette := currentPalette()
	font := m.QBaseWidget.ResolveFont()

	renderer.SetDrawColor(palette.menu.R, palette.menu.G, palette.menu.B, 255)
	renderer.RenderFillRect(&sdl.FRect{X: 0, Y: 0, W: localBounds.W, H: localBounds.H})

	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, 255)
	renderer.RenderRect(&sdl.FRect{X: 0, Y: 0, W: localBounds.W, H: localBounds.H})

	for i, act := range m.actions {
		if !act.Visible {
			continue
		}
		r := m.itemRectAt(i, localBounds.W)
		if act.separator {
			cy := r.Y + r.H/2
			renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 255)
			renderer.RenderLine(r.X+6, cy, r.X+r.W-6, cy)
			continue
		}

		isHovered := i == m.hoveredIndex && act.Enabled
		if isHovered {
			drawSoftRoundedRect(renderer, sdl.FRect{X: r.X, Y: r.Y, W: r.W, H: r.H}, palette.accent, palette.accent)
		}

		if font == nil {
			continue
		}

		tc := palette.text
		if !act.Enabled {
			tc = palette.disabledText
		} else if isHovered {
			tc = selectionTextColor()
		}

		if act.Checkable && act.Checked {
			renderer.SetDrawColor(tc.R, tc.G, tc.B, 255)
			cx := r.X + 10
			cy := r.Y + r.H/2
			renderer.RenderLine(cx, cy, cx+3, cy+3)
			renderer.RenderLine(cx+3, cy+3, cx+8, cy-3)
		}

		_, th := MeasureText(font, act.Text)
		ty := r.Y + (r.H-th)/2
		RenderText(renderer, font, act.Text, r.X+24, ty, tc)

		if act.subMenu != nil {
			cx := r.X + r.W - 12
			cy := r.Y + r.H/2
			renderer.SetDrawColor(tc.R, tc.G, tc.B, 255)
			renderer.RenderLine(cx-2, cy-4, cx+2, cy)
			renderer.RenderLine(cx+2, cy, cx-2, cy+4)
		} else if act.Shortcut != "" {
			sw, sh := MeasureText(font, act.Shortcut)
			scCol := palette.placeholder
			if isHovered {
				scCol = selectionTextColor()
			}
			RenderText(renderer, font, act.Shortcut, r.X+r.W-sw-10, r.Y+(r.H-sh)/2, scCol)
		}
	}
}

func (m *QMenu) OnPopupClosed() {
	m.popupWin = nil
	m.hoveredIndex = -1
	m.openSubMenu = nil
	if m.onClosed != nil {
		m.onClosed()
	}
}

type QMenuBar struct {
	QBaseWidget
	menus        []*QMenu
	menuRects    []QRect
	hoveredIndex int
	activeIndex  int
	ownerWindow  *QWindow
}

func NewQMenuBar() *QMenuBar {
	return &QMenuBar{
		hoveredIndex: -1,
		activeIndex:  -1,
	}
}

func (mb *QMenuBar) AddMenu(title string) *QMenu {
	m := NewQMenu(title)
	mb.AddMenuObject(m)
	return m
}

func (mb *QMenuBar) AddMenuObject(menu *QMenu) *QMenu {
	if menu != nil {
		menu.ownerBar = mb
		mb.menus = append(mb.menus, menu)
		mb.updateLayout()
	}
	return menu
}

func (mb *QMenuBar) SetBounds(bounds QRect) {
	mb.QBaseWidget.SetBounds(bounds)
	mb.updateLayout()
}

func (mb *QMenuBar) updateLayout() {
	bounds := mb.GetBounds()
	font := mb.ResolveFont()
	mb.menuRects = make([]QRect, len(mb.menus))
	curX := bounds.X + 4
	for i, m := range mb.menus {
		tw := float32(len([]rune(m.Title))) * 8
		if font != nil {
			tw, _ = MeasureText(font, m.Title)
		}
		w := tw + 18
		mb.menuRects[i] = QRect{X: curX, Y: bounds.Y + 2, W: w, H: max(bounds.H-4, 0)}
		curX += w + 2
	}
}

func (mb *QMenuBar) menuIndexAt(px, py float32) int {
	for i, r := range mb.menuRects {
		if r.Contains(px, py) {
			return i
		}
	}
	return -1
}

func (mb *QMenuBar) openMenuAt(index int) {
	if index < 0 || index >= len(mb.menus) || mb.ownerWindow == nil {
		return
	}
	if app := QApp(); app != nil {
		app.CloseAllPopups()
	}
	mb.activeIndex = index
	m := mb.menus[index]
	r := mb.menuRects[index]
	m.onClosed = func() {
		if mb.activeIndex == index {
			mb.activeIndex = -1
		}
	}
	m.PopupRelativeTo(mb.ownerWindow, nil, int32(r.X), int32(r.Y+r.H+1))
}

func (mb *QMenuBar) switchMenuOnHover(winX, winY float32) bool {
	if mb.activeIndex < 0 {
		return false
	}
	idx := mb.menuIndexAt(winX, winY)
	if idx >= 0 && idx != mb.activeIndex {
		mb.openMenuAt(idx)
		return true
	}
	return false
}

func (mb *QMenuBar) HandleEvent(event *sdl.Event) bool {
	bounds := mb.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		if bounds.Contains(me.X, me.Y) {
			mb.hoveredIndex = mb.menuIndexAt(me.X, me.Y)
			if mb.activeIndex >= 0 && mb.hoveredIndex >= 0 && mb.hoveredIndex != mb.activeIndex {
				mb.openMenuAt(mb.hoveredIndex)
			}
		} else {
			mb.hoveredIndex = -1
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && bounds.Contains(be.X, be.Y) {
			idx := mb.menuIndexAt(be.X, be.Y)
			if idx >= 0 {
				if mb.activeIndex == idx {
					if app := QApp(); app != nil {
						app.CloseAllPopups()
					}
					mb.activeIndex = -1
				} else {
					mb.openMenuAt(idx)
				}
				return true
			}
		}
	}
	return false
}

func (mb *QMenuBar) HandleShortcut(ke *sdl.KeyboardEvent) bool {
	if (ke.Mod & sdl.KMOD_CTRL) == 0 {
		return false
	}
	keyName := strings.ToUpper(ke.Key.KeyName())
	if keyName == "" {
		return false
	}
	target := "CTRL+" + keyName
	var scan func(menus []*QMenu) bool
	scan = func(menus []*QMenu) bool {
		for _, m := range menus {
			for _, act := range m.actions {
				if act.Enabled && strings.EqualFold(strings.ReplaceAll(act.Shortcut, " ", ""), target) {
					act.Trigger()
					return true
				}
				if act.subMenu != nil && scan([]*QMenu{act.subMenu}) {
					return true
				}
			}
		}
		return false
	}
	return scan(mb.menus)
}

func (mb *QMenuBar) Draw(renderer *sdl.Renderer) {
	bounds := mb.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	renderer.SetDrawColor(palette.menu.R, palette.menu.G, palette.menu.B, palette.menu.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(bounds.X, bounds.Y+bounds.H-1, bounds.X+bounds.W, bounds.Y+bounds.H-1)

	font := mb.ResolveFont()
	if font == nil {
		return
	}

	for i, m := range mb.menus {
		r := mb.menuRects[i]
		isActive := i == mb.activeIndex
		isHovered := i == mb.hoveredIndex

		if isActive {
			drawSoftRoundedRect(renderer, sdl.FRect{X: r.X, Y: r.Y, W: r.W, H: r.H}, palette.accent, palette.accent)
		} else if isHovered {
			drawSoftRoundedRect(renderer, sdl.FRect{X: r.X, Y: r.Y, W: r.W, H: r.H}, palette.buttonHover, palette.border)
		}

		tc := palette.text
		if isActive {
			tc = selectionTextColor()
		}
		tw, th := MeasureText(font, m.Title)
		RenderText(renderer, font, m.Title, r.X+(r.W-tw)/2, r.Y+(r.H-th)/2, tc)
	}
}

func drawSoftRoundedRect(renderer *sdl.Renderer, r sdl.FRect, fill, border sdl.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	renderer.SetDrawColor(fill.R, fill.G, fill.B, fill.A)
	if r.W >= 4 && r.H >= 4 {
		renderer.RenderFillRect(&sdl.FRect{X: r.X + 1, Y: r.Y, W: r.W - 2, H: r.H})
		renderer.RenderFillRect(&sdl.FRect{X: r.X, Y: r.Y + 1, W: r.W, H: r.H - 2})
	} else {
		renderer.RenderFillRect(&r)
	}

	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	l, t, right, b := r.X, r.Y, r.X+r.W-1, r.Y+r.H-1
	if r.W >= 4 && r.H >= 4 {
		renderer.RenderLine(l+1, t, right-1, t)
		renderer.RenderLine(l+1, b, right-1, b)
		renderer.RenderLine(l, t+1, l, b-1)
		renderer.RenderLine(right, t+1, right, b-1)
	} else {
		renderer.RenderRect(&r)
	}
}

func defaultFontManager() *fontManager {
	return globalFontManager
}
