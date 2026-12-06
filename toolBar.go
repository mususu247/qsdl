package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

const (
	toolBarDefaultHeight float32 = 36
	toolBarPadX          float32 = 8
	toolBarPadY          float32 = 4
	toolBarSpacing       float32 = 4
	toolBarSepWidth      float32 = 9
)

type toolBarEntry struct {
	action    *QAction
	separator bool
	widget    QWidget
	bounds    QRect
}

// QToolBar は QAction や任意のウィジェットを水平に並べるツールバーです。
type QToolBar struct {
	QBaseWidget
	Title       string
	Orientation QLayoutDirection
	Movable     bool

	entries      []toolBarEntry
	hoveredIndex int
	pressedIndex int
}

func NewQToolBar(title string) *QToolBar {
	return &QToolBar{
		Title:        title,
		Orientation:  QDirectionHorizontal,
		hoveredIndex: -1,
		pressedIndex: -1,
	}
}

// AddAction は新しいアクションボタンをツールバーに追加して返します。
func (tb *QToolBar) AddAction(text string) *QAction {
	act := NewQAction(text)
	tb.AddActionObject(act)
	return act
}

// AddActionObject は既存の QAction（メニューと共有可能）をツールバーに追加します。
func (tb *QToolBar) AddActionObject(action *QAction) *QAction {
	if action == nil {
		return nil
	}
	tb.entries = append(tb.entries, toolBarEntry{action: action})
	tb.updateItemBounds()
	return action
}

// AddSeparator はツールボタン間の縦区切り線を追加します。
func (tb *QToolBar) AddSeparator() {
	tb.entries = append(tb.entries, toolBarEntry{separator: true})
	tb.updateItemBounds()
}

// AddWidget は QComboBox や QLineEdit などの任意ウィジェットをツールバー内に埋め込みます。
func (tb *QToolBar) AddWidget(w QWidget) {
	if w == nil {
		return
	}
	tb.entries = append(tb.entries, toolBarEntry{widget: w})
	tb.AddChild(w)
	tb.updateItemBounds()
}

func (tb *QToolBar) Clear() {
	tb.entries = nil
	tb.children = nil
	tb.hoveredIndex = -1
	tb.pressedIndex = -1
}

func (tb *QToolBar) SetBounds(bounds QRect) {
	tb.QBaseWidget.SetBounds(bounds)
	tb.updateItemBounds()
}

func (tb *QToolBar) measureActionWidth(font *ttf.Font, act *QAction) float32 {
	tw, _ := MeasureText(font, act.Text)
	if font == nil {
		tw = float32(len([]rune(act.Text))) * 8
	}
	w := tw + 20
	if act.Checkable {
		w += 10
	}
	return max(w, 32)
}

func (tb *QToolBar) updateItemBounds() {
	bounds := tb.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	font := tb.ResolveFont()
	itemH := max(bounds.H-toolBarPadY*2, 0)
	curX := bounds.X + toolBarPadX
	y := bounds.Y + toolBarPadY

	for i := range tb.entries {
		ent := &tb.entries[i]
		if ent.separator {
			ent.bounds = QRect{X: curX, Y: y, W: toolBarSepWidth, H: itemH}
			curX += toolBarSepWidth + toolBarSpacing
			continue
		}
		if ent.widget != nil {
			w := float32(120)
			h := itemH
			if fp, ok := ent.widget.(fixedSizeProvider); ok {
				if fw := fp.FixedWidth(); fw > 0 {
					w = fw
				}
				if fh := fp.FixedHeight(); fh > 0 {
					h = min(fh, itemH)
				}
			}
			wy := y + (itemH-h)/2
			ent.bounds = QRect{X: curX, Y: wy, W: w, H: h}
			ent.widget.SetBounds(ent.bounds)
			curX += w + toolBarSpacing
			continue
		}
		if ent.action != nil {
			if !ent.action.Visible {
				ent.bounds = QRect{}
				continue
			}
			w := tb.measureActionWidth(font, ent.action)
			ent.bounds = QRect{X: curX, Y: y, W: w, H: itemH}
			curX += w + toolBarSpacing
		}
	}
}

func (tb *QToolBar) actionIndexAt(px, py float32) int {
	for i, ent := range tb.entries {
		if ent.action != nil && ent.action.Visible && ent.action.Enabled && ent.bounds.Contains(px, py) {
			return i
		}
	}
	return -1
}

func (tb *QToolBar) HandleEvent(event *sdl.Event) bool {
	tb.updateItemBounds()

	// 埋め込まれた子ウィジェット（QComboBox / QLineEdit 等）へ優先転送
	for i := len(tb.children) - 1; i >= 0; i-- {
		if tb.children[i].HandleEvent(event) {
			return true
		}
	}

	bounds := tb.GetBounds()
	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		if bounds.Contains(me.X, me.Y) {
			tb.hoveredIndex = tb.actionIndexAt(me.X, me.Y)
		} else {
			tb.hoveredIndex = -1
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && bounds.Contains(be.X, be.Y) {
			idx := tb.actionIndexAt(be.X, be.Y)
			if idx >= 0 {
				tb.pressedIndex = idx
				return true
			}
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) && tb.pressedIndex >= 0 {
			idx := tb.pressedIndex
			tb.pressedIndex = -1
			if tb.actionIndexAt(be.X, be.Y) == idx {
				tb.entries[idx].action.Trigger()
			}
			return true
		}
	}
	return false
}

func (tb *QToolBar) Draw(renderer *sdl.Renderer) {
	bounds := tb.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	tb.updateItemBounds()
	palette := currentPalette()

	// 1. ツールバー背景と下端区切り線
	bg := palette.menu
	if tb.hasBackgroundColor {
		bg = tb.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	// 上端に微細な光沢ハイライト、下端に境界線
	hl := palette.buttonHighlight
	renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
	renderer.RenderLine(bounds.X, bounds.Y, bounds.X+bounds.W, bounds.Y)

	renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
	renderer.RenderLine(bounds.X, bounds.Y+bounds.H-1, bounds.X+bounds.W, bounds.Y+bounds.H-1)

	font := tb.ResolveFont()
	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + 2),
		Y: int32(bounds.Y + 1),
		W: int32(max(bounds.W-4, 0)),
		H: int32(max(bounds.H-2, 0)),
	})

	// 2. ツールボタン・区切り線の描画
	for i, ent := range tb.entries {
		if ent.separator {
			cx := ent.bounds.X + ent.bounds.W/2
			y1 := ent.bounds.Y + 3
			y2 := ent.bounds.Y + ent.bounds.H - 3
			if y2 > y1 {
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
				renderer.RenderLine(cx, y1, cx, y2)
				renderer.SetDrawColor(hl.R, hl.G, hl.B, hl.A)
				renderer.RenderLine(cx+1, y1, cx+1, y2)
			}
			continue
		}

		act := ent.action
		if act == nil || !act.Visible || ent.bounds.W <= 0 || ent.bounds.H <= 0 {
			continue
		}

		isHovered := i == tb.hoveredIndex && act.Enabled
		isPressed := i == tb.pressedIndex && act.Enabled
		isChecked := act.Checkable && act.Checked

		r := sdl.FRect{X: ent.bounds.X, Y: ent.bounds.Y, W: ent.bounds.W, H: ent.bounds.H}

		if isPressed {
			drawSoftRoundedRect(renderer, r, palette.buttonPressed, palette.accent)
		} else if isChecked {
			drawSoftRoundedRect(renderer, r, palette.buttonChecked, palette.accent)
		} else if isHovered {
			drawSoftRoundedRect(renderer, r, palette.buttonHover, palette.accent)
		}

		if font != nil && act.Text != "" {
			textCol := palette.text
			if !act.Enabled {
				textCol = palette.disabledText
			} else if isChecked {
				textCol = palette.accent
			}

			padLeft := float32(10)
			if act.Checkable {
				// チェック可能アクションには左端に小さなインジケータードットを表示
				dotCol := palette.border
				if isChecked {
					dotCol = palette.accent
				}
				fillCircle(renderer, r.X+10, r.Y+r.H/2, 3.0, dotCol)
				padLeft = 18
			}

			availW := max(r.W-padLeft-10, 0)
			disp := ElideTextTTF(font, act.Text, availW)
			tw, th := MeasureText(font, disp)
			tx := r.X + padLeft + (availW-tw)/2
			ty := r.Y + (r.H-th)/2
			if isPressed {
				tx += 1
				ty += 1
			}
			RenderText(renderer, font, disp, tx, ty, textCol)
		}
	}

	restoreClip(renderer, prevClip)

	// 3. 埋め込まれた子ウィジェット描画
	for _, child := range tb.children {
		child.Draw(renderer)
	}
}
