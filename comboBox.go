package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

const (
	comboItemHeight      float32 = 28
	comboMaxVisibleItems int     = 8
)

type QComboBox struct {
	QBaseWidget
	Enabled         bool
	placeholderText string

	items             []string
	currentIndex      int
	hovered           bool
	focused           bool
	popupWin          *QPopupWindow
	popupHoverIndex   int
	Frame             bool
	MaxVisibleItems   int
	Editable          bool
	DuplicatesEnabled bool
	MaxCount          int

	scrollY          float32
	draggingScroll   bool
	scrollDragStartY float32
	scrollStartVal   float32
	scrollHovered    bool

	CurrentIndexChanged QSignal[int]
	CurrentTextChanged  QSignal[string]
}

func NewQComboBox() *QComboBox {
	return &QComboBox{
		Enabled:         true,
		currentIndex:    -1,
		popupHoverIndex: -1,
	}
}

func (c *QComboBox) SetEditable(editable bool)     { c.Editable = editable }
func (c *QComboBox) SetDuplicatesEnabled(dup bool) { c.DuplicatesEnabled = dup }
func (c *QComboBox) SetFrame(frame bool)           { c.Frame = frame }

func (c *QComboBox) SetMaxVisibleItems(maxItems int) {
	if maxItems > 0 {
		c.MaxVisibleItems = maxItems
	}
}

func (c *QComboBox) SetMaxCount(maxCount int) {
	if maxCount >= 0 {
		c.MaxCount = maxCount
	}
}

func (c *QComboBox) SetPlaceholderText(text string) { c.placeholderText = text }
func (c *QComboBox) PlaceholderText() string        { return c.placeholderText }
func (c *QComboBox) Count() int                     { return len(c.items) }
func (c *QComboBox) CurrentIndex() int              { return c.currentIndex }

func (c *QComboBox) CurrentText() string {
	if c.currentIndex >= 0 && c.currentIndex < len(c.items) {
		return c.items[c.currentIndex]
	}
	return ""
}

func (c *QComboBox) ItemText(index int) string {
	if index < 0 || index >= len(c.items) {
		return ""
	}
	return c.items[index]
}

func (c *QComboBox) AddItem(text string) {
	c.items = append(c.items, text)
	if c.currentIndex < 0 && c.placeholderText == "" {
		c.SetCurrentIndex(0)
	}
}

func (c *QComboBox) AddItems(texts []string) {
	for _, t := range texts {
		c.AddItem(t)
	}
}

func (c *QComboBox) Clear() {
	c.closePopup()
	prevIdx := c.currentIndex
	c.items = nil
	c.currentIndex = -1
	c.scrollY = 0
	if prevIdx != -1 {
		c.CurrentIndexChanged.Emit(-1)
		c.CurrentTextChanged.Emit("")
	}
}

func (c *QComboBox) SetCurrentIndex(index int) {
	if index < -1 || index >= len(c.items) || c.currentIndex == index {
		return
	}
	c.currentIndex = index
	c.CurrentIndexChanged.Emit(index)
	c.CurrentTextChanged.Emit(c.CurrentText())
}

func (c *QComboBox) SetEnabled(enabled bool) {
	c.Enabled = enabled
	if !enabled {
		c.hovered = false
		c.focused = false
		c.closePopup()
	}
}

func (c *QComboBox) openPopup() {
	if !c.Enabled || len(c.items) == 0 {
		return
	}
	var owner *QWindow
	if app := QApp(); app != nil {
		owner = app.ActiveWindow()
	}
	if owner == nil {
		return
	}

	c.closePopup()
	bounds := c.GetBounds()
	maxVis := min(len(c.items), comboMaxVisibleItems)
	popW := max(bounds.W, 120)
	popH := float32(maxVis)*comboItemHeight + 8

	c.popupHoverIndex = c.currentIndex
	c.scrollY = 0
	if c.currentIndex >= comboMaxVisibleItems {
		c.scrollY = float32(c.currentIndex-comboMaxVisibleItems+1) * comboItemHeight
	}

	pw, err := NewQPopupWindow(owner, nil, int32(bounds.X), int32(bounds.Y+bounds.H+2), int32(popW), int32(popH), c)
	if err == nil {
		c.popupWin = pw
	}
}

func (c *QComboBox) closePopup() {
	if c.popupWin != nil {
		pw := c.popupWin
		c.popupWin = nil
		pw.Close()
	}
}

func (c *QComboBox) popupScrollMetrics(localW, localH float32) (vVis bool, track, thumb QRect, maxY float32) {
	const padY float32 = 4
	const sbW float32 = 10
	viewH := max(localH-padY*2, 0)
	totalH := float32(len(c.items)) * comboItemHeight
	if totalH <= viewH || viewH <= 0 {
		return false, QRect{}, QRect{}, 0
	}
	maxY = totalH - viewH
	track = QRect{X: localW - sbW - 2, Y: padY, W: sbW, H: viewH}
	thumbH := clampFloat32(track.H*(viewH/totalH), 20, track.H)
	ratio := clampFloat32(c.scrollY/maxY, 0, 1)
	thumb = QRect{X: track.X, Y: track.Y + (track.H-thumbH)*ratio, W: track.W, H: thumbH}
	return true, track, thumb, maxY
}

func (c *QComboBox) HandleEvent(event *sdl.Event) bool {
	if !c.Enabled {
		return false
	}
	bounds := c.GetBounds()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		c.hovered = bounds.Contains(me.X, me.Y)
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if bounds.Contains(be.X, be.Y) {
			c.focused = true
			if c.popupWin != nil {
				c.closePopup()
			} else {
				c.openPopup()
			}
			return true
		}
		c.focused = false

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if (c.hovered || c.focused) && c.popupWin == nil && len(c.items) > 0 {
			if we.Y > 0 && c.currentIndex > 0 {
				c.SetCurrentIndex(c.currentIndex - 1)
			} else if we.Y < 0 && c.currentIndex < len(c.items)-1 {
				c.SetCurrentIndex(c.currentIndex + 1)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !c.focused || len(c.items) == 0 {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_DOWN:
			if c.currentIndex < len(c.items)-1 {
				c.SetCurrentIndex(c.currentIndex + 1)
			}
			return true
		case sdl.K_UP:
			if c.currentIndex > 0 {
				c.SetCurrentIndex(c.currentIndex - 1)
			}
			return true
		case sdl.K_SPACE, sdl.K_RETURN, sdl.K_KP_ENTER:
			c.openPopup()
			return true
		}
	}
	return false
}

func (c *QComboBox) Draw(renderer *sdl.Renderer) {
	bounds := c.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()
	rect := sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}

	bg := palette.button
	border := palette.buttonBorder
	if !c.Enabled {
		bg = palette.disabledSurface
		border = palette.border
	} else if c.popupWin != nil || c.focused {
		bg = palette.surface
		border = palette.accent
	} else if c.hovered {
		bg = palette.buttonHover
		border = palette.accent
	}
	if c.hasBackgroundColor {
		bg = c.backgroundColor
	}

	drawSoftRoundedRect(renderer, rect, bg, border)

	if c.Enabled && c.popupWin == nil && bounds.W > 4 && bounds.H > 3 {
		hl := palette.buttonHighlight
		renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
		renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
	}

	// 右端ドロップダウン矢印
	const arrowAreaW float32 = 26
	arrowCol := palette.text
	if !c.Enabled {
		arrowCol = palette.disabledText
	} else if c.popupWin != nil || c.hovered {
		arrowCol = palette.accent
	}
	cx := bounds.X + bounds.W - arrowAreaW/2
	cy := bounds.Y + bounds.H/2
	renderer.SetDrawColor(arrowCol.R, arrowCol.G, arrowCol.B, arrowCol.A)
	renderer.RenderLine(cx-4, cy-2, cx, cy+2)
	renderer.RenderLine(cx-4, cy-1, cx, cy+3)
	renderer.RenderLine(cx, cy+2, cx+4, cy-2)
	renderer.RenderLine(cx, cy+3, cx+4, cy-1)

	// テキストまたはプレースホルダー描画
	if font := c.ResolveFont(); font != nil {
		const padX float32 = 10
		availW := max(bounds.W-padX-arrowAreaW, 0)
		dispLabel := ""
		isPlaceholder := false
		if c.currentIndex >= 0 && c.currentIndex < len(c.items) {
			dispLabel = c.items[c.currentIndex]
		} else if c.placeholderText != "" {
			dispLabel = c.placeholderText
			isPlaceholder = true
		}

		if availW > 0 && dispLabel != "" {
			disp := ElideTextTTF(font, dispLabel, availW)
			_, th := MeasureText(font, disp)
			ty := bounds.Y + (bounds.H-th)/2

			tc := palette.text
			if !c.Enabled {
				tc = palette.disabledText
			} else if isPlaceholder {
				tc = palette.placeholder
			} else if c.hasTextColor {
				tc = c.textColor
			}
			RenderText(renderer, font, disp, bounds.X+padX, ty, tc)
		}
	}
}

func (c *QComboBox) HandlePopupEvent(event *sdl.Event) bool {
	if c.popupWin == nil {
		return false
	}
	localW := float32(c.popupWin.width)
	localH := float32(c.popupWin.height)
	vVis, vTrack, vThumb, vMaxY := c.popupScrollMetrics(localW, localH)
	const padY float32 = 4

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		c.scrollHovered = vVis && vTrack.Contains(me.X, me.Y)
		if c.draggingScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - c.scrollDragStartY
				c.scrollY = clampFloat32(c.scrollStartVal+(delta/movable)*vMaxY, 0, vMaxY)
			}
			return true
		}
		if me.Y >= padY && me.Y < localH-padY {
			idx := int(((me.Y - padY) + c.scrollY) / comboItemHeight)
			if idx >= 0 && idx < len(c.items) {
				c.popupHoverIndex = idx
			}
		}
		return true

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if vVis && vTrack.Contains(be.X, be.Y) {
			if vThumb.Contains(be.X, be.Y) {
				c.draggingScroll = true
				c.scrollDragStartY = be.Y
				c.scrollStartVal = c.scrollY
			} else if movable := vTrack.H - vThumb.H; movable > 0 {
				ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
				c.scrollY = ratio * vMaxY
				c.draggingScroll = true
				c.scrollDragStartY = be.Y
				c.scrollStartVal = c.scrollY
			}
			return true
		}
		if be.Y >= padY && be.Y < localH-padY {
			idx := int(((be.Y - padY) + c.scrollY) / comboItemHeight)
			if idx >= 0 && idx < len(c.items) {
				c.SetCurrentIndex(idx)
				c.closePopup()
			}
		}
		return true

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && c.draggingScroll {
			c.draggingScroll = false
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		c.scrollY = clampFloat32(c.scrollY-we.Y*comboItemHeight*2, 0, vMaxY)
		return true

	case sdl.EVENT_KEY_DOWN:
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_ESCAPE:
			c.closePopup()
			return true
		case sdl.K_DOWN:
			if c.popupHoverIndex < len(c.items)-1 {
				c.popupHoverIndex++
			}
			return true
		case sdl.K_UP:
			if c.popupHoverIndex > 0 {
				c.popupHoverIndex--
			}
			return true
		case sdl.K_RETURN, sdl.K_KP_ENTER:
			if c.popupHoverIndex >= 0 && c.popupHoverIndex < len(c.items) {
				c.SetCurrentIndex(c.popupHoverIndex)
			}
			c.closePopup()
			return true
		}
	}
	return false
}

func (c *QComboBox) DrawPopup(renderer *sdl.Renderer, localBounds QRect) {
	palette := currentPalette()
	font := c.ResolveFont()

	renderer.SetDrawColor(palette.menu.R, palette.menu.G, palette.menu.B, 255)
	renderer.RenderFillRect(&sdl.FRect{X: 0, Y: 0, W: localBounds.W, H: localBounds.H})
	renderer.SetDrawColor(palette.menuBorder.R, palette.menuBorder.G, palette.menuBorder.B, 255)
	renderer.RenderRect(&sdl.FRect{X: 0, Y: 0, W: localBounds.W, H: localBounds.H})
	vVis, vTrack, vThumb, _ := c.popupScrollMetrics(localBounds.W, localBounds.H)

	const padY float32 = 4
	rightMargin := float32(4)
	if vVis {
		rightMargin = 14
	}
	innerW := max(localBounds.W-4-rightMargin, 0)

	if font != nil && innerW > 0 {
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: 2,
			Y: int32(padY),
			W: int32(innerW + 2),
			H: int32(max(localBounds.H-padY*2, 0)),
		})
		curY := padY - c.scrollY
		for i, item := range c.items {
			if curY+comboItemHeight < 0 {
				curY += comboItemHeight
				continue
			}
			if curY > localBounds.H {
				break
			}

			isHovered := i == c.popupHoverIndex
			isSelected := i == c.currentIndex
			r := sdl.FRect{X: 4, Y: curY + 1, W: innerW, H: comboItemHeight - 2}
			if isHovered {
				drawSoftRoundedRect(renderer, r, palette.accent, palette.accent)
			}
			tc := palette.text
			if isHovered {
				tc = selectionTextColor()
			} else if isSelected {
				tc = palette.accent
			}

			if isSelected {
				renderer.SetDrawColor(tc.R, tc.G, tc.B, 255)
				cx := r.X + 8
				cy := r.Y + r.H/2
				renderer.RenderLine(cx, cy, cx+3, cy+3)
				renderer.RenderLine(cx+3, cy+3, cx+8, cy-3)
			}

			disp := ElideTextTTF(font, item, max(innerW-28, 0))
			_, th := MeasureText(font, disp)
			RenderText(renderer, font, disp, r.X+22, r.Y+(r.H-th)/2, tc)
			curY += comboItemHeight
		}
		restoreClip(renderer, prevClip)
	}

	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})
		sbCol := palette.scrollbar
		if c.draggingScroll || c.scrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}
}

func (c *QComboBox) OnPopupClosed() {
	c.popupWin = nil
	c.draggingScroll = false
}

func clampFloat32(v, minV, maxV float32) float32 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
