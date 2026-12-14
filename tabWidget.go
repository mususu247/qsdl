package qsdl

import (
	"fmt"
	"unicode/utf8"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

const (
	tabBarHeight    float32 = 34
	tabCloseBtnSize float32 = 16
	tabCloseBtnPad  float32 = 8
	tabGap          float32 = 3
	tabSideMargin   float32 = 6
)

type QTabPosition int

const (
	QTabPositionTop QTabPosition = iota
	QTabPositionBottom
)

type qTabPage struct {
	title   string
	widget  QWidget
	enabled bool
}

type QTabWidget struct {
	QBaseWidget
	pages           []qTabPage
	currentIndex    int
	hoveredTab      int
	hoveredCloseTab int
	pressedTab      int
	pressedCloseTab int
	focused         bool
	tabsClosable    bool
	tabPosition     QTabPosition
	Movable         bool
	DocumentMode    bool

	CurrentChanged    QSignal[int]
	TabCloseRequested QSignal[int]
}

func NewQTabWidget() *QTabWidget {
	return &QTabWidget{
		currentIndex:    -1,
		hoveredTab:      -1,
		hoveredCloseTab: -1,
		pressedTab:      -1,
		pressedCloseTab: -1,
	}
}

func (tw *QTabWidget) SetTabsClosable(closable bool) { tw.tabsClosable = closable }
func (tw *QTabWidget) SetMovable(movable bool)       { tw.Movable = movable }
func (tw *QTabWidget) SetDocumentMode(mode bool)     { tw.DocumentMode = mode }

func (w *QTabWidget) AddTab(title string, page QWidget) int {
	if page == nil {
		panic("tab page must not be nil")
	}
	index := len(w.pages)
	w.pages = append(w.pages, qTabPage{title: title, widget: page, enabled: true})
	w.AddChild(page)
	if w.currentIndex < 0 {
		w.setCurrentIndex(index)
	}
	w.updatePageBounds()
	return index
}

func (w *QTabWidget) RemoveTab(index int) error {
	if index < 0 || index >= len(w.pages) {
		return fmt.Errorf("tab index %d is out of range", index)
	}
	removed := w.pages[index].widget
	w.pages = append(w.pages[:index], w.pages[index+1:]...)

	for i, child := range w.children {
		if child == removed {
			w.children = append(w.children[:i], w.children[i+1:]...)
			break
		}
	}

	if len(w.pages) == 0 {
		w.currentIndex = -1
		w.CurrentChanged.Emit(-1)
		return nil
	}

	if w.currentIndex >= len(w.pages) {
		w.currentIndex = len(w.pages) - 1
	}
	if !w.pages[w.currentIndex].enabled {
		if next := w.findNearestEnabledTab(w.currentIndex); next >= 0 {
			w.currentIndex = next
		}
	}
	w.updatePageBounds()
	w.CurrentChanged.Emit(w.currentIndex)
	return nil
}

func (w *QTabWidget) Count() int                { return len(w.pages) }
func (w *QTabWidget) TabsClosable() bool        { return w.tabsClosable }
func (w *QTabWidget) CurrentIndex() int         { return w.currentIndex }
func (w *QTabWidget) TabPosition() QTabPosition { return w.tabPosition }

func (w *QTabWidget) SetTabEnabled(index int, enabled bool) error {
	if index < 0 || index >= len(w.pages) {
		return fmt.Errorf("tab index %d is out of range", index)
	}
	if w.pages[index].enabled == enabled {
		return nil
	}
	w.pages[index].enabled = enabled
	if !enabled && w.currentIndex == index {
		if next := w.findNearestEnabledTab(index); next >= 0 {
			w.setCurrentIndex(next)
		}
	}
	return nil
}

func (w *QTabWidget) IsTabEnabled(index int) bool {
	if index < 0 || index >= len(w.pages) {
		return false
	}
	return w.pages[index].enabled
}

func (w *QTabWidget) SetTabText(index int, title string) error {
	if index < 0 || index >= len(w.pages) {
		return fmt.Errorf("tab index %d is out of range", index)
	}
	w.pages[index].title = title
	return nil
}

func (w *QTabWidget) TabText(index int) string {
	if index < 0 || index >= len(w.pages) {
		return ""
	}
	return w.pages[index].title
}

func (w *QTabWidget) CurrentWidget() QWidget {
	if w.currentIndex < 0 || w.currentIndex >= len(w.pages) {
		return nil
	}
	return w.pages[w.currentIndex].widget
}

func (w *QTabWidget) SetTabPosition(position QTabPosition) error {
	if position != QTabPositionTop && position != QTabPositionBottom {
		return fmt.Errorf("invalid tab position %d", position)
	}
	if w.tabPosition == position {
		return nil
	}
	w.tabPosition = position
	w.updatePageBounds()
	return nil
}

func (w *QTabWidget) SetCurrentIndex(index int) error {
	if index < 0 || index >= len(w.pages) {
		return fmt.Errorf("tab index %d is out of range", index)
	}
	if !w.pages[index].enabled {
		return fmt.Errorf("tab index %d is disabled", index)
	}
	if w.currentIndex == index {
		return nil
	}
	w.setCurrentIndex(index)
	return nil
}

func (w *QTabWidget) setCurrentIndex(index int) {
	if index < 0 || index >= len(w.pages) || !w.pages[index].enabled {
		return
	}
	if w.currentIndex == index {
		return
	}
	w.currentIndex = index
	w.updatePageBounds()
	w.CurrentChanged.Emit(index)
}

func (w *QTabWidget) findNearestEnabledTab(from int) int {
	for i := from + 1; i < len(w.pages); i++ {
		if w.pages[i].enabled {
			return i
		}
	}
	for i := from - 1; i >= 0; i-- {
		if w.pages[i].enabled {
			return i
		}
	}
	return -1
}

func (w *QTabWidget) SetBounds(bounds QRect) {
	w.QBaseWidget.SetBounds(bounds)
	w.updatePageBounds()
}

func (w *QTabWidget) Children() []QWidget {
	if page := w.CurrentWidget(); page != nil {
		return []QWidget{page}
	}
	return nil
}

func (w *QTabWidget) HandleEvent(event *sdl.Event) bool {
	bounds := w.GetBounds()
	tabBar := w.tabBarBounds(bounds)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		w.hoveredTab = -1
		w.hoveredCloseTab = -1
		if tabBar.Contains(me.X, me.Y) {
			idx := w.tabIndexAt(me.X, me.Y)
			if idx >= 0 && w.pages[idx].enabled {
				w.hoveredTab = idx
				if w.tabsClosable && w.closeButtonRect(idx).Contains(me.X, me.Y) {
					w.hoveredCloseTab = idx
				}
			}
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if tabBar.Contains(be.X, be.Y) {
				w.focused = true
				idx := w.tabIndexAt(be.X, be.Y)
				if idx >= 0 && w.pages[idx].enabled {
					if w.tabsClosable && w.closeButtonRect(idx).Contains(be.X, be.Y) {
						w.pressedCloseTab = idx
					} else {
						w.pressedTab = idx
					}
				}
				return true
			}
			w.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && (w.pressedTab >= 0 || w.pressedCloseTab >= 0) {
			idx := w.tabIndexAt(be.X, be.Y)
			pressedTab := w.pressedTab
			pressedClose := w.pressedCloseTab
			w.pressedTab = -1
			w.pressedCloseTab = -1

			if pressedClose >= 0 {
				if idx == pressedClose && w.tabsClosable && w.closeButtonRect(idx).Contains(be.X, be.Y) {
					w.TabCloseRequested.Emit(idx)
				}
				return true
			}
			if pressedTab >= 0 && idx == pressedTab && w.pages[idx].enabled {
				w.setCurrentIndex(idx)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if w.focused && len(w.pages) > 1 {
			ke := event.KeyboardEvent()
			switch ke.Key {
			case sdl.K_LEFT:
				for i := w.currentIndex - 1; i >= 0; i-- {
					if w.pages[i].enabled {
						w.setCurrentIndex(i)
						break
					}
				}
				return true
			case sdl.K_RIGHT:
				for i := w.currentIndex + 1; i < len(w.pages); i++ {
					if w.pages[i].enabled {
						w.setCurrentIndex(i)
						break
					}
				}
				return true
			}
		}
	}

	if page := w.CurrentWidget(); page != nil {
		return page.HandleEvent(event)
	}
	return false
}
func (w *QTabWidget) Draw(renderer *sdl.Renderer) {
	bounds := w.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	surface := palette.surface
	if w.hasBackgroundColor {
		surface = w.backgroundColor
	}

	tabHeight := min(bounds.H, tabBarHeight)
	tabBar := w.tabBarBounds(bounds)
	isBottom := w.tabPosition == QTabPositionBottom

	renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, palette.window.A)
	renderer.RenderFillRect(&sdl.FRect{X: tabBar.X, Y: tabBar.Y, W: tabBar.W, H: tabBar.H})

	pageY := bounds.Y + tabHeight
	if isBottom {
		pageY = bounds.Y
	}
	pageH := max(bounds.H-tabHeight, 0)
	pageRect := &sdl.FRect{
		X: bounds.X,
		Y: pageY,
		W: bounds.W,
		H: pageH,
	}
	renderer.SetDrawColor(surface.R, surface.G, surface.B, surface.A)
	renderer.RenderFillRect(pageRect)
	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderRect(pageRect)

	font := w.ResolveFont()
	tabRects := w.tabRects(font, bounds)

	for index, page := range w.pages {
		tr := tabRects[index]
		tabRect := sdl.FRect{X: tr.X, Y: tr.Y, W: tr.W, H: tr.H}
		isSelected := index == w.currentIndex && page.enabled

		tabBg := palette.button
		if !page.enabled {
			tabBg = palette.disabledSurface
		} else if isSelected {
			tabBg = palette.accent
		} else if index == w.hoveredTab {
			tabBg = palette.buttonHover
		}

		w.drawRoundedTab(renderer, tabRect, tabBg, palette.window, palette.border, palette.accent, isSelected, isBottom)

		labelPadLeft := float32(12)
		labelPadRight := float32(12)
		if w.tabsClosable {
			labelPadRight = tabCloseBtnSize + tabCloseBtnPad + 4
		}
		labelAvailW := max(tr.W-labelPadLeft-labelPadRight, 0)

		if font != nil && labelAvailW > 0 {
			text := ElideTextTTF(font, page.title, labelAvailW)
			textW, textH := MeasureText(font, text)
			textColor := palette.text
			if !page.enabled {
				textColor = palette.disabledText
			} else if isSelected {
				textColor = selectionTextColor()
			} else if index != w.hoveredTab {
				textColor = palette.placeholder
			}
			if w.hasTextColor && page.enabled && !isSelected {
				textColor = w.textColor
			}
			textX := tr.X + labelPadLeft + (labelAvailW-textW)/2
			textY := tr.Y + (tr.H-textH)/2
			RenderText(renderer, font, text, textX, textY, textColor)
		}

		if w.tabsClosable {
			closeRect := w.closeButtonRectFromTab(tr)
			isCloseHover := page.enabled && index == w.hoveredCloseTab
			if isCloseHover {
				renderer.SetDrawColor(210, 65, 65, 230)
				renderer.RenderFillRect(&sdl.FRect{
					X: closeRect.X,
					Y: closeRect.Y,
					W: closeRect.W,
					H: closeRect.H,
				})
			}

			crossColor := palette.placeholder
			if !page.enabled {
				crossColor = palette.disabledText
			} else if isCloseHover {
				crossColor = sdl.Color{R: 255, G: 255, B: 255, A: 255}
			} else if isSelected {
				crossColor = selectionTextColor()
			} else if index == w.hoveredTab {
				crossColor = palette.text
			}

			renderer.SetDrawColor(crossColor.R, crossColor.G, crossColor.B, crossColor.A)
			inset := float32(4.5)
			x1, y1 := closeRect.X+inset, closeRect.Y+inset
			x2, y2 := closeRect.X+closeRect.W-inset, closeRect.Y+closeRect.H-inset
			renderer.RenderLine(x1, y1, x2, y2)
			renderer.RenderLine(x2, y1, x1, y2)
		}
	}

	if page := w.CurrentWidget(); page != nil {
		page.Draw(renderer)
	}
}

func (w *QTabWidget) drawRoundedTab(
	renderer *sdl.Renderer,
	rect sdl.FRect,
	bg, outerBg, border, accent sdl.Color,
	isSelected, isBottom bool,
) {
	if rect.W < 8 || rect.H < 6 {
		renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
		renderer.RenderFillRect(&rect)
		renderer.SetDrawColor(border.R, border.G, border.B, border.A)
		renderer.RenderRect(&rect)
		return
	}

	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&rect)

	edgeColor := border
	if isSelected {
		edgeColor = accent
	}
	renderer.SetDrawColor(edgeColor.R, edgeColor.G, edgeColor.B, edgeColor.A)
	renderer.RenderRect(&rect)

	l := rect.X
	r := rect.X + rect.W - 1
	renderer.SetDrawColor(outerBg.R, outerBg.G, outerBg.B, outerBg.A)

	if !isBottom {
		t := rect.Y
		renderer.RenderFillRect(&sdl.FRect{X: l, Y: t, W: 2, H: 2})
		renderer.RenderFillRect(&sdl.FRect{X: r - 1, Y: t, W: 2, H: 2})

		renderer.SetDrawColor(edgeColor.R, edgeColor.G, edgeColor.B, edgeColor.A)
		renderer.RenderPoint(l+2, t)
		renderer.RenderPoint(l+1, t+1)
		renderer.RenderPoint(l, t+2)
		renderer.RenderPoint(r-2, t)
		renderer.RenderPoint(r-1, t+1)
		renderer.RenderPoint(r, t+2)
	} else {
		b := rect.Y + rect.H - 1
		renderer.RenderFillRect(&sdl.FRect{X: l, Y: b - 1, W: 2, H: 2})
		renderer.RenderFillRect(&sdl.FRect{X: r - 1, Y: b - 1, W: 2, H: 2})

		renderer.SetDrawColor(edgeColor.R, edgeColor.G, edgeColor.B, edgeColor.A)
		renderer.RenderPoint(l+2, b)
		renderer.RenderPoint(l+1, b-1)
		renderer.RenderPoint(l, b-2)
		renderer.RenderPoint(r-2, b)
		renderer.RenderPoint(r-1, b-1)
		renderer.RenderPoint(r, b-2)
	}
}

func (w *QTabWidget) tabRects(font *ttf.Font, bounds QRect) []QRect {
	widths := w.tabWidths(font, bounds.W)
	rects := make([]QRect, len(widths))
	tabHeight := min(bounds.H, tabBarHeight)
	tabBar := w.tabBarBounds(bounds)
	isBottom := w.tabPosition == QTabPositionBottom

	x := bounds.X + tabSideMargin
	for i, width := range widths {
		isSelected := i == w.currentIndex && w.pages[i].enabled
		offsetY := float32(3)
		if isSelected {
			offsetY = 0
		}
		y := tabBar.Y + offsetY
		h := max(tabHeight-offsetY, 0)
		if isBottom {
			y = tabBar.Y
		}
		rects[i] = QRect{X: x, Y: y, W: width, H: h}
		x += width + tabGap
	}
	return rects
}

func (w *QTabWidget) closeButtonRect(index int) QRect {
	rects := w.tabRects(w.ResolveFont(), w.GetBounds())
	if index < 0 || index >= len(rects) {
		return QRect{}
	}
	return w.closeButtonRectFromTab(rects[index])
}

func (w *QTabWidget) closeButtonRectFromTab(tr QRect) QRect {
	return QRect{
		X: tr.X + tr.W - tabCloseBtnSize - tabCloseBtnPad,
		Y: tr.Y + (tr.H-tabCloseBtnSize)/2,
		W: tabCloseBtnSize,
		H: tabCloseBtnSize,
	}
}

func (w *QTabWidget) tabIndexAt(x, y float32) int {
	rects := w.tabRects(w.ResolveFont(), w.GetBounds())
	for index, r := range rects {
		if r.Contains(x, y) {
			return index
		}
	}
	return -1
}

func (w *QTabWidget) tabBarBounds(bounds QRect) QRect {
	height := min(bounds.H, tabBarHeight)
	y := bounds.Y
	if w.tabPosition == QTabPositionBottom {
		y += bounds.H - height
	}
	return QRect{X: bounds.X, Y: y, W: bounds.W, H: height}
}

func (w *QTabWidget) tabWidths(font *ttf.Font, totalWidth float32) []float32 {
	widths := make([]float32, len(w.pages))
	if len(widths) == 0 {
		return widths
	}
	totalGaps := tabGap * float32(max(len(widths)-1, 0))
	availableWidth := max(totalWidth-tabSideMargin*2-totalGaps, 0)
	totalWidthHint := float32(0)

	extraPad := float32(28)
	if w.tabsClosable {
		extraPad += tabCloseBtnSize + tabCloseBtnPad
	}

	for index, page := range w.pages {
		textWidth, _ := MeasureText(font, page.title)
		if font == nil {
			textWidth = float32(utf8.RuneCountInString(page.title) * 8)
		}
		widths[index] = max(textWidth+extraPad, 80)
		totalWidthHint += widths[index]
	}
	if totalWidthHint > availableWidth {
		for index := range widths {
			widths[index] = availableWidth / float32(len(widths))
		}
	}
	return widths
}

func (w *QTabWidget) updatePageBounds() {
	bounds := w.GetBounds()
	tabHeight := min(bounds.H, tabBarHeight)
	pageY := bounds.Y + tabHeight + 8
	if w.tabPosition == QTabPositionBottom {
		pageY = bounds.Y + 8
	}
	pageBounds := QRect{
		X: bounds.X + 8,
		Y: pageY,
		W: max(bounds.W-16, 0),
		H: max(bounds.H-tabHeight-16, 0),
	}
	for _, page := range w.pages {
		page.widget.SetBounds(pageBounds)
	}
}

func (tw *QTabWidget) SizeHint() (float32, float32) { return 280, 200 }
