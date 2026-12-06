package qsdl

import (
	"math"

	"github.com/Zyko0/go-sdl3/sdl"
)

// QGraphicsItemFlag は図形アイテムの操作可否フラグです。
type QGraphicsItemFlag uint32

const (
	ItemIsMovable    QGraphicsItemFlag = 1 << iota // マウスドラッグで移動可能
	ItemIsSelectable                               // クリックで選択可能
)

// QGraphicsItem は QGraphicsScene 上に配置できる2D図形の共通インターフェースです。
type QGraphicsItem interface {
	Pos() (x, y float32)
	SetPos(x, y float32)
	BoundingRect() QRect
	Flags() QGraphicsItemFlag
	SetFlags(flags QGraphicsItemFlag)
	SetFlag(flag QGraphicsItemFlag, enabled bool) // ← 追加
	IsSelected() bool
	SetSelected(selected bool)
	ZValue() float32
	SetZValue(z float32)
	Paint(renderer *sdl.Renderer, view *QGraphicsView)
}

func (b *QBaseGraphicsItem) SetFlag(flag QGraphicsItemFlag, enabled bool) {
	if enabled {
		b.flags |= flag
	} else {
		b.flags &^= flag
	}
}

func (l *QGraphicsLineItem) SetPos(x, y float32) {
	dx := x - l.x
	dy := y - l.y
	l.x = x
	l.y = y
	l.X2 += dx
	l.Y2 += dy
}

// QBaseGraphicsItem は全図形アイテムの共通基盤です。
type QBaseGraphicsItem struct {
	x, y     float32
	flags    QGraphicsItemFlag
	selected bool
	zValue   float32
}

func (b *QBaseGraphicsItem) Pos() (float32, float32)      { return b.x, b.y }
func (b *QBaseGraphicsItem) SetPos(x, y float32)          { b.x, b.y = x, y }
func (b *QBaseGraphicsItem) Flags() QGraphicsItemFlag     { return b.flags }
func (b *QBaseGraphicsItem) SetFlags(f QGraphicsItemFlag) { b.flags = f }
func (b *QBaseGraphicsItem) IsSelected() bool             { return b.selected }
func (b *QBaseGraphicsItem) SetSelected(sel bool)         { b.selected = sel }
func (b *QBaseGraphicsItem) ZValue() float32              { return b.zValue }
func (b *QBaseGraphicsItem) SetZValue(z float32)          { b.zValue = z }

// QGraphicsRectItem は矩形アイテム（角丸にも対応）です。
type QGraphicsRectItem struct {
	QBaseGraphicsItem
	W, H      float32
	FillColor sdl.Color
	PenColor  sdl.Color
	HasFill   bool
	HasPen    bool
	Rounded   bool
}

func NewQGraphicsRectItem(x, y, w, h float32) *QGraphicsRectItem {
	return &QGraphicsRectItem{
		QBaseGraphicsItem: QBaseGraphicsItem{x: x, y: y, flags: ItemIsSelectable},
		W:                 w,
		H:                 h,
		FillColor:         sdl.Color{R: 70, G: 140, B: 225, A: 220},
		PenColor:          sdl.Color{R: 30, G: 80, B: 150, A: 255},
		HasFill:           true,
		HasPen:            true,
	}
}

func (r *QGraphicsRectItem) BoundingRect() QRect { return QRect{X: 0, Y: 0, W: r.W, H: r.H} }

func (r *QGraphicsRectItem) Paint(renderer *sdl.Renderer, view *QGraphicsView) {
	sr := view.sceneRectToScreen(QRect{X: r.x, Y: r.y, W: r.W, H: r.H})
	frect := sdl.FRect{X: sr.X, Y: sr.Y, W: sr.W, H: sr.H}

	prevMode, _ := renderer.DrawBlendMode()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)

	if r.Rounded && r.HasFill && r.HasPen {
		drawSoftRoundedRect(renderer, frect, r.FillColor, r.PenColor)
	} else {
		if r.HasFill {
			renderer.SetDrawColor(r.FillColor.R, r.FillColor.G, r.FillColor.B, r.FillColor.A)
			renderer.RenderFillRect(&frect)
		}
		if r.HasPen {
			renderer.SetDrawColor(r.PenColor.R, r.PenColor.G, r.PenColor.B, r.PenColor.A)
			renderer.RenderRect(&frect)
		}
	}
	renderer.SetDrawBlendMode(prevMode)
}

// QGraphicsEllipseItem は楕円・円アイテム（外接矩形 x, y, w, h で指定）です。
type QGraphicsEllipseItem struct {
	QBaseGraphicsItem
	W, H      float32
	FillColor sdl.Color
	PenColor  sdl.Color
	HasFill   bool
	HasPen    bool
}

func NewQGraphicsEllipseItem(x, y, w, h float32) *QGraphicsEllipseItem {
	return &QGraphicsEllipseItem{
		QBaseGraphicsItem: QBaseGraphicsItem{x: x, y: y, flags: ItemIsSelectable},
		W:                 w,
		H:                 h,
		FillColor:         sdl.Color{R: 235, G: 120, B: 75, A: 225},
		PenColor:          sdl.Color{R: 150, G: 55, B: 25, A: 255},
		HasFill:           true,
		HasPen:            true,
	}
}

func (e *QGraphicsEllipseItem) BoundingRect() QRect { return QRect{X: 0, Y: 0, W: e.W, H: e.H} }

func (e *QGraphicsEllipseItem) Paint(renderer *sdl.Renderer, view *QGraphicsView) {
	sr := view.sceneRectToScreen(QRect{X: e.x, Y: e.y, W: e.W, H: e.H})
	if sr.W <= 1 || sr.H <= 1 {
		return
	}
	cx := sr.X + sr.W/2
	cy := sr.Y + sr.H/2
	rx := sr.W / 2
	ry := sr.H / 2

	prevMode, _ := renderer.DrawBlendMode()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)

	if e.HasFill {
		renderer.SetDrawColor(e.FillColor.R, e.FillColor.G, e.FillColor.B, e.FillColor.A)
		for dy := -ry; dy <= ry; dy += 1.0 {
			normY := dy / ry
			if normY*normY <= 1.0 {
				halfW := rx * float32(math.Sqrt(float64(1.0-normY*normY)))
				renderer.RenderLine(cx-halfW, cy+dy, cx+halfW, cy+dy)
			}
		}
	}
	if e.HasPen {
		renderer.SetDrawColor(e.PenColor.R, e.PenColor.G, e.PenColor.B, e.PenColor.A)
		const segs = 48
		for i := 0; i < segs; i++ {
			a1 := float64(i) * 2 * math.Pi / segs
			a2 := float64(i+1) * 2 * math.Pi / segs
			x1 := cx + rx*float32(math.Cos(a1))
			y1 := cy + ry*float32(math.Sin(a1))
			x2 := cx + rx*float32(math.Cos(a2))
			y2 := cy + ry*float32(math.Sin(a2))
			renderer.RenderLine(x1, y1, x2, y2)
		}
	}
	renderer.SetDrawBlendMode(prevMode)
}

// QGraphicsLineItem は2点間を結ぶ線分アイテムです。
type QGraphicsLineItem struct {
	QBaseGraphicsItem
	X2, Y2   float32
	PenColor sdl.Color
	Thick    bool
}

func NewQGraphicsLineItem(x1, y1, x2, y2 float32) *QGraphicsLineItem {
	return &QGraphicsLineItem{
		QBaseGraphicsItem: QBaseGraphicsItem{x: x1, y: y1, flags: ItemIsSelectable},
		X2:                x2,
		Y2:                y2,
		PenColor:          sdl.Color{R: 60, G: 160, B: 110, A: 255},
		Thick:             true,
	}
}

func (l *QGraphicsLineItem) BoundingRect() QRect {
	minX := min(0, l.X2-l.x)
	minY := min(0, l.Y2-l.y)
	maxX := max(0, l.X2-l.x)
	maxY := max(0, l.Y2-l.y)
	return QRect{X: minX - 4, Y: minY - 4, W: maxX - minX + 8, H: maxY - minY + 8}
}

func (l *QGraphicsLineItem) Paint(renderer *sdl.Renderer, view *QGraphicsView) {
	sx1, sy1 := view.sceneToScreen(l.x, l.y)
	sx2, sy2 := view.sceneToScreen(l.X2, l.Y2)
	renderer.SetDrawColor(l.PenColor.R, l.PenColor.G, l.PenColor.B, l.PenColor.A)
	renderer.RenderLine(sx1, sy1, sx2, sy2)
	if l.Thick {
		renderer.RenderLine(sx1+1, sy1, sx2+1, sy2)
		renderer.RenderLine(sx1, sy1+1, sx2, sy2+1)
	}
}

// QGraphicsTextItem はシーン座標上に文字列を配置するアイテムです。
type QGraphicsTextItem struct {
	QBaseGraphicsItem
	Text      string
	TextColor sdl.Color
	HasColor  bool
}

func NewQGraphicsTextItem(text string, x, y float32) *QGraphicsTextItem {
	return &QGraphicsTextItem{
		QBaseGraphicsItem: QBaseGraphicsItem{x: x, y: y, flags: ItemIsSelectable | ItemIsMovable},
		Text:              text,
	}
}

func (t *QGraphicsTextItem) BoundingRect() QRect {
	w := float32(len([]rune(t.Text)))*10 + 8
	return QRect{X: 0, Y: 0, W: max(w, 24), H: 24}
}

func (t *QGraphicsTextItem) Paint(renderer *sdl.Renderer, view *QGraphicsView) {
	font := view.ResolveFont()
	if font == nil || t.Text == "" {
		return
	}
	sx, sy := view.sceneToScreen(t.x, t.y)
	col := currentPalette().text
	if t.HasColor {
		col = t.TextColor
	}
	RenderText(renderer, font, t.Text, sx, sy, col)
}

// QGraphicsScene は複数の QGraphicsItem を管理する2D空間モデルです。
type QGraphicsScene struct {
	items            []QGraphicsItem
	SceneRect        QRect
	HasSceneRect     bool
	SelectionChanged QSignal[[]QGraphicsItem]
}

func NewQGraphicsScene() *QGraphicsScene {
	return &QGraphicsScene{}
}

func (s *QGraphicsScene) AddItem(item QGraphicsItem) QGraphicsItem {
	if item == nil {
		return nil
	}
	s.items = append(s.items, item)
	return item
}

func (s *QGraphicsScene) RemoveItem(target QGraphicsItem) {
	for i, it := range s.items {
		if it == target {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return
		}
	}
}

func (s *QGraphicsScene) Clear() {
	s.items = nil
	s.SelectionChanged.Emit(nil)
}

func (s *QGraphicsScene) Items() []QGraphicsItem {
	return append([]QGraphicsItem(nil), s.items...)
}

func (s *QGraphicsScene) AddRect(x, y, w, h float32) *QGraphicsRectItem {
	it := NewQGraphicsRectItem(x, y, w, h)
	s.AddItem(it)
	return it
}

func (s *QGraphicsScene) AddEllipse(x, y, w, h float32) *QGraphicsEllipseItem {
	it := NewQGraphicsEllipseItem(x, y, w, h)
	s.AddItem(it)
	return it
}

func (s *QGraphicsScene) AddLine(x1, y1, x2, y2 float32) *QGraphicsLineItem {
	it := NewQGraphicsLineItem(x1, y1, x2, y2)
	s.AddItem(it)
	return it
}

func (s *QGraphicsScene) AddText(text string, x, y float32) *QGraphicsTextItem {
	it := NewQGraphicsTextItem(text, x, y)
	s.AddItem(it)
	return it
}

func (s *QGraphicsScene) ClearSelection() {
	changed := false
	for _, it := range s.items {
		if it.IsSelected() {
			it.SetSelected(false)
			changed = true
		}
	}
	if changed {
		s.SelectionChanged.Emit(nil)
	}
}

func (s *QGraphicsScene) SelectedItems() []QGraphicsItem {
	var sel []QGraphicsItem
	for _, it := range s.items {
		if it.IsSelected() {
			sel = append(sel, it)
		}
	}
	return sel
}

func (s *QGraphicsScene) itemAt(sx, sy float32) QGraphicsItem {
	// 後から追加された（手前の）アイテムを優先してヒット判定
	for i := len(s.items) - 1; i >= 0; i-- {
		it := s.items[i]
		ix, iy := it.Pos()
		br := it.BoundingRect()
		worldRect := QRect{X: ix + br.X, Y: iy + br.Y, W: br.W, H: br.H}
		if worldRect.Contains(sx, sy) {
			return it
		}
	}
	return nil
}

// QGraphicsView は QGraphicsScene をズーム・パン付きで表示するキャンバスウィジェットです。
type QGraphicsView struct {
	QBaseWidget
	scene       *QGraphicsScene
	zoom        float32
	panX        float32
	panY        float32
	GridVisible bool
	GridStep    float32

	focused     bool
	panning     bool
	panStartX   float32
	panStartY   float32
	panOrigX    float32
	panOrigY    float32
	movingItem  QGraphicsItem
	moveOffsetX float32
	moveOffsetY float32

	// 縦・横スクロールバー状態
	draggingVScroll   bool
	vScrollDragStartY float32
	vScrollStartPanY  float32
	vScrollHovered    bool

	draggingHScroll   bool
	hScrollDragStartX float32
	hScrollStartPanX  float32
	hScrollHovered    bool
}

func NewQGraphicsView(scene *QGraphicsScene) *QGraphicsView {
	return &QGraphicsView{
		scene:       scene,
		zoom:        1.0,
		GridVisible: true,
		GridStep:    25.0,
	}
}

func (v *QGraphicsView) SetScene(scene *QGraphicsScene) { v.scene = scene }
func (v *QGraphicsView) Scene() *QGraphicsScene         { return v.scene }
func (v *QGraphicsView) Zoom() float32                  { return v.zoom }
func (v *QGraphicsView) SetGridVisible(show bool)       { v.GridVisible = show }

func (v *QGraphicsView) SetZoom(z float32) {
	v.zoom = clampFloat32(z, 0.2, 5.0)
}

func (v *QGraphicsView) ResetTransform() {
	v.zoom = 1.0
	v.panX = 0
	v.panY = 0
}

func (v *QGraphicsView) sceneToScreen(sx, sy float32) (float32, float32) {
	b := v.GetBounds()
	return b.X + v.panX + sx*v.zoom, b.Y + v.panY + sy*v.zoom
}

func (v *QGraphicsView) screenToScene(px, py float32) (float32, float32) {
	b := v.GetBounds()
	return (px - b.X - v.panX) / v.zoom, (py - b.Y - v.panY) / v.zoom
}

func (v *QGraphicsView) sceneRectToScreen(r QRect) QRect {
	x, y := v.sceneToScreen(r.X, r.Y)
	return QRect{X: x, Y: y, W: r.W * v.zoom, H: r.H * v.zoom}
}

func (v *QGraphicsView) HandleEvent(event *sdl.Event) bool {
	bounds := v.GetBounds()
	vVis, vTrack, vThumb, minPanY, maxPanY, hVis, hTrack, hThumb, minPanX, maxPanX, vp := v.scrollBarMetrics()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		v.vScrollHovered = vVis && vTrack.Contains(me.X, me.Y)
		v.hScrollHovered = hVis && hTrack.Contains(me.X, me.Y)

		if v.draggingVScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - v.vScrollDragStartY
				span := maxPanY - minPanY
				v.panY = clampFloat32(v.vScrollStartPanY-(delta/movable)*span, minPanY, maxPanY)
			}
			return true
		}
		if v.draggingHScroll && hVis {
			if movable := hTrack.W - hThumb.W; movable > 0 {
				delta := me.X - v.hScrollDragStartX
				span := maxPanX - minPanX
				v.panX = clampFloat32(v.hScrollStartPanX-(delta/movable)*span, minPanX, maxPanX)
			}
			return true
		}
		if v.panning {
			v.panX = v.panOrigX + (me.X - v.panStartX)
			v.panY = v.panOrigY + (me.Y - v.panStartY)
			return true
		}
		if v.movingItem != nil {
			sx, sy := v.screenToScene(me.X, me.Y)
			v.movingItem.SetPos(sx-v.moveOffsetX, sy-v.moveOffsetY)
			return true
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if !bounds.Contains(be.X, be.Y) {
			v.focused = false
			return false
		}
		v.focused = true

		if be.Button == uint8(sdl.BUTTON_LEFT) {
			// 縦スクロールバー操作
			if vVis && vTrack.Contains(be.X, be.Y) {
				if vThumb.Contains(be.X, be.Y) {
					v.draggingVScroll = true
					v.vScrollDragStartY = be.Y
					v.vScrollStartPanY = v.panY
				} else if movable := vTrack.H - vThumb.H; movable > 0 {
					ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
					v.panY = maxPanY - ratio*(maxPanY-minPanY)
					v.draggingVScroll = true
					v.vScrollDragStartY = be.Y
					v.vScrollStartPanY = v.panY
				}
				return true
			}

			// 横スクロールバー操作
			if hVis && hTrack.Contains(be.X, be.Y) {
				if hThumb.Contains(be.X, be.Y) {
					v.draggingHScroll = true
					v.hScrollDragStartX = be.X
					v.hScrollStartPanX = v.panX
				} else if movable := hTrack.W - hThumb.W; movable > 0 {
					ratio := clampFloat32((be.X-hThumb.W/2-hTrack.X)/movable, 0, 1)
					v.panX = maxPanX - ratio*(maxPanX-minPanX)
					v.draggingHScroll = true
					v.hScrollDragStartX = be.X
					v.hScrollStartPanX = v.panX
				}
				return true
			}
		}

		if be.Button == uint8(sdl.BUTTON_MIDDLE) || be.Button == uint8(sdl.BUTTON_RIGHT) {
			v.panning = true
			v.panStartX = be.X
			v.panStartY = be.Y
			v.panOrigX = v.panX
			v.panOrigY = v.panY
			return true
		}

		if be.Button == uint8(sdl.BUTTON_LEFT) && v.scene != nil && vp.Contains(be.X, be.Y) {
			sx, sy := v.screenToScene(be.X, be.Y)
			hit := v.scene.itemAt(sx, sy)
			if hit != nil {
				if (hit.Flags() & ItemIsSelectable) != 0 {
					if !hit.IsSelected() {
						v.scene.ClearSelection()
						hit.SetSelected(true)
						v.scene.SelectionChanged.Emit(v.scene.SelectedItems())
					}
				}
				if (hit.Flags() & ItemIsMovable) != 0 {
					ix, iy := hit.Pos()
					v.movingItem = hit
					v.moveOffsetX = sx - ix
					v.moveOffsetY = sy - iy
				}
			} else {
				v.scene.ClearSelection()
			}
			return true
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if v.panning || v.movingItem != nil || v.draggingVScroll || v.draggingHScroll {
			v.panning = false
			v.movingItem = nil
			v.draggingVScroll = false
			v.draggingHScroll = false
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) {
			mod := sdl.GetModState()
			if (mod & sdl.KMOD_CTRL) != 0 {
				// Ctrl+ホイールでカーソル中心ズーム
				beforeSX, beforeSY := v.screenToScene(we.MouseX, we.MouseY)
				factor := float32(1.12)
				if we.Y < 0 {
					factor = 1.0 / 1.12
				}
				v.SetZoom(v.zoom * factor)
				v.panX = (we.MouseX - bounds.X) - beforeSX*v.zoom
				v.panY = (we.MouseY - bounds.Y) - beforeSY*v.zoom
			} else if (mod & sdl.KMOD_SHIFT) != 0 {
				// Shift+ホイールで横スクロール
				v.panX = clampFloat32(v.panX+we.Y*40, minPanX, maxPanX)
			} else {
				// 通常ホイールで縦・横スクロール
				v.panY = clampFloat32(v.panY+we.Y*40, minPanY, maxPanY)
				v.panX = clampFloat32(v.panX-we.X*40, minPanX, maxPanX)
			}
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !v.focused {
			return false
		}
		ke := event.KeyboardEvent()
		switch ke.Key {
		case sdl.K_UP:
			v.panY = clampFloat32(v.panY+30, minPanY, maxPanY)
			return true
		case sdl.K_DOWN:
			v.panY = clampFloat32(v.panY-30, minPanY, maxPanY)
			return true
		case sdl.K_LEFT:
			v.panX = clampFloat32(v.panX+30, minPanX, maxPanX)
			return true
		case sdl.K_RIGHT:
			v.panX = clampFloat32(v.panX-30, minPanX, maxPanX)
			return true
		case sdl.K_R, sdl.K_0:
			v.ResetTransform()
			return true
		case sdl.K_DELETE, sdl.K_BACKSPACE:
			if v.scene != nil {
				for _, it := range v.scene.SelectedItems() {
					v.scene.RemoveItem(it)
				}
				v.scene.SelectionChanged.Emit(nil)
			}
			return true
		}
	}
	return false
}

func (v *QGraphicsView) Draw(renderer *sdl.Renderer) {
	bounds := v.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	// 1. キャンバス背景
	bg := palette.surface
	if v.hasBackgroundColor {
		bg = v.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + 1),
		Y: int32(bounds.Y + 1),
		W: int32(max(bounds.W-2, 0)),
		H: int32(max(bounds.H-2, 0)),
	})

	// 2. 方眼グリッド描画（GridVisible 時）
	if v.GridVisible && v.GridStep > 4 {
		stepPx := v.GridStep * v.zoom
		if stepPx >= 6 {
			prevMode, _ := renderer.DrawBlendMode()
			renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
			renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, 65)

			startX := bounds.X + float32(math.Mod(float64(v.panX), float64(stepPx)))
			for x := startX; x < bounds.X+bounds.W; x += stepPx {
				renderer.RenderLine(x, bounds.Y, x, bounds.Y+bounds.H)
			}
			startY := bounds.Y + float32(math.Mod(float64(v.panY), float64(stepPx)))
			for y := startY; y < bounds.Y+bounds.H; y += stepPx {
				renderer.RenderLine(bounds.X, y, bounds.X+bounds.W, y)
			}
			renderer.SetDrawBlendMode(prevMode)
		}
	}

	// 3. シーン上の全アイテム描画と選択バウンディングボックス
	if v.scene != nil {
		for _, it := range v.scene.items {
			it.Paint(renderer, v)

			if it.IsSelected() {
				ix, iy := it.Pos()
				br := it.BoundingRect()
				sr := v.sceneRectToScreen(QRect{X: ix + br.X, Y: iy + br.Y, W: br.W, H: br.H})
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
				renderer.RenderRect(&sdl.FRect{X: sr.X - 2, Y: sr.Y - 2, W: sr.W + 4, H: sr.H + 4})
			}
		}
	}

	restoreClip(renderer, prevClip)
	vVis, vTrack, vThumb, _, _, hVis, hTrack, hThumb, _, _, vp := v.scrollBarMetrics()

	prevClip, _ = renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(vp.X),
		Y: int32(vp.Y),
		W: int32(max(vp.W, 0)),
		H: int32(max(vp.H, 0)),
	})

	// （既存の 2. 方眼グリッド描画 〜 3. シーン上の全アイテム描画）

	restoreClip(renderer, prevClip)
	// 4. 縦・横スクロールバー描画
	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})
		sbCol := palette.scrollbar
		if v.draggingVScroll || v.vScrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}
	if hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: hTrack.X, Y: hTrack.Y, W: hTrack.W, H: hTrack.H})
		sbCol := palette.scrollbar
		if v.draggingHScroll || v.hScrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: hThumb.X, Y: hThumb.Y + 1, W: hThumb.W, H: hThumb.H - 2})
	}
	if vVis && hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: hTrack.Y, W: vTrack.W, H: hTrack.H})
	}

	// 4. 外枠線
	border := palette.border
	if v.focused {
		border = palette.accent
	}
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}
func (s *QGraphicsScene) SetSceneRect(r QRect) {
	s.SceneRect = r
	s.HasSceneRect = true
}

// effectiveSceneRect は SceneRect が設定されていればそれを、未設定なら全アイテムの外接矩形（最低 800x600）を返します。
func (s *QGraphicsScene) effectiveSceneRect() QRect {
	if s == nil {
		return QRect{X: 0, Y: 0, W: 800, H: 600}
	}
	if s.HasSceneRect && s.SceneRect.W > 0 && s.SceneRect.H > 0 {
		return s.SceneRect
	}
	minX, minY := float32(0), float32(0)
	maxX, maxY := float32(800), float32(600)
	for _, it := range s.items {
		ix, iy := it.Pos()
		br := it.BoundingRect()
		if ix+br.X < minX {
			minX = ix + br.X
		}
		if iy+br.Y < minY {
			minY = iy + br.Y
		}
		if ix+br.X+br.W+80 > maxX {
			maxX = ix + br.X + br.W + 80
		}
		if iy+br.Y+br.H+80 > maxY {
			maxY = iy + br.Y + br.H + 80
		}
	}
	return QRect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

func (v *QGraphicsView) scrollBarMetrics() (
	vVis bool, vTrack, vThumb QRect, minPanY, maxPanY float32,
	hVis bool, hTrack, hThumb QRect, minPanX, maxPanX float32,
	vp QRect,
) {
	bounds := v.GetBounds()
	const borderPad float32 = 1.0
	const sbSize float32 = 10.0

	rawW := max(bounds.W-borderPad*2, 0)
	rawH := max(bounds.H-borderPad*2, 0)
	sr := v.scene.effectiveSceneRect()
	contentW := sr.W * v.zoom
	contentH := sr.H * v.zoom

	vVis = contentH > rawH && rawH > sbSize
	hVis = contentW > rawW && rawW > sbSize
	if vVis && contentW > max(rawW-sbSize, 0) {
		hVis = true
	}
	if hVis && contentH > max(rawH-sbSize, 0) {
		vVis = true
	}

	viewW := rawW
	if vVis {
		viewW = max(viewW-sbSize, 0)
	}
	viewH := rawH
	if hVis {
		viewH = max(viewH-sbSize, 0)
	}

	vp = QRect{X: bounds.X + borderPad, Y: bounds.Y + borderPad, W: viewW, H: viewH}

	// panX/panY の可動範囲（シーン左端がビュー左端に来るときが maxPan、右端が来るときが minPan）
	maxPanX = -sr.X * v.zoom
	minPanX = viewW - (sr.X+sr.W)*v.zoom
	if minPanX > maxPanX {
		minPanX = maxPanX
	}

	maxPanY = -sr.Y * v.zoom
	minPanY = viewH - (sr.Y+sr.H)*v.zoom
	if minPanY > maxPanY {
		minPanY = maxPanY
	}

	if vVis && viewH > 0 {
		vTrack = QRect{
			X: bounds.X + bounds.W - sbSize - borderPad,
			Y: bounds.Y + borderPad,
			W: sbSize,
			H: viewH,
		}
		thumbH := clampFloat32(vTrack.H*(viewH/contentH), 24, vTrack.H)
		span := maxPanY - minPanY
		ratio := float32(0)
		if span > 0 {
			ratio = clampFloat32((maxPanY-v.panY)/span, 0, 1)
		}
		vThumb = QRect{
			X: vTrack.X,
			Y: vTrack.Y + (vTrack.H-thumbH)*ratio,
			W: vTrack.W,
			H: thumbH,
		}
	}

	if hVis && viewW > 0 {
		hTrack = QRect{
			X: bounds.X + borderPad,
			Y: bounds.Y + bounds.H - sbSize - borderPad,
			W: viewW,
			H: sbSize,
		}
		thumbW := clampFloat32(hTrack.W*(viewW/contentW), 24, hTrack.W)
		span := maxPanX - minPanX
		ratio := float32(0)
		if span > 0 {
			ratio = clampFloat32((maxPanX-v.panX)/span, 0, 1)
		}
		hThumb = QRect{
			X: hTrack.X + (hTrack.W-thumbW)*ratio,
			Y: hTrack.Y,
			W: thumbW,
			H: hTrack.H,
		}
	}

	return vVis, vTrack, vThumb, minPanY, maxPanY, hVis, hTrack, hThumb, minPanX, maxPanX, vp
}
