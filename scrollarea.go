package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

type contentSizeProvider interface {
	contentPreferredSize() (float32, float32)
}

// QScrollArea は任意のウィジェットやレイアウトをスクロール表示できる汎用コンテナです。
type QScrollArea struct {
	QBaseWidget
	widget          QWidget
	widgetResizable bool
	contentW        float32
	contentH        float32
	hasManualSize   bool

	scrollX           float32
	scrollY           float32
	draggingVScroll   bool
	vScrollDragStartY float32
	vScrollStartVal   float32
	vScrollHovered    bool

	draggingHScroll   bool
	hScrollDragStartX float32
	hScrollStartVal   float32
	hScrollHovered    bool

	focused bool
}

func NewQScrollArea() *QScrollArea {
	return &QScrollArea{
		widgetResizable: true,
	}
}

// SetWidget はスクロール領域に表示する子ウィジェット（またはレイアウト）を設定します。
func (s *QScrollArea) SetWidget(w QWidget) {
	s.widget = w
	s.children = nil
	s.scrollX = 0
	s.scrollY = 0
	if w != nil {
		s.AddChild(w)
	}
	s.updateContentGeometry()
}

func (s *QScrollArea) Widget() QWidget {
	return s.widget
}

func (s *QScrollArea) TakeWidget() QWidget {
	w := s.widget
	s.widget = nil
	s.children = nil
	return w
}

// SetWidgetResizable はビューポートよりコンテンツが小さい場合に自動で引き伸ばすか設定します（Qtの setWidgetResizable に相当）。
func (s *QScrollArea) SetWidgetResizable(resizable bool) {
	s.widgetResizable = resizable
	s.updateContentGeometry()
}

func (s *QScrollArea) WidgetResizable() bool {
	return s.widgetResizable
}

// SetContentSize は内包ウィジェットの仮想コンテンツサイズ（幅・高さ）を明示的に指定します。
func (s *QScrollArea) SetContentSize(w, h float32) {
	s.contentW = max(w, 0)
	s.contentH = max(h, 0)
	s.hasManualSize = true
	s.updateContentGeometry()
}

func (s *QScrollArea) SetBounds(bounds QRect) {
	s.QBaseWidget.SetBounds(bounds)
	s.updateContentGeometry()
}

func (s *QScrollArea) desiredContentSize() (w, h float32) {
	if s.widget == nil {
		return 0, 0
	}
	if s.hasManualSize {
		return s.contentW, s.contentH
	}
	if fp, ok := s.widget.(fixedSizeProvider); ok {
		if fw := fp.FixedWidth(); fw > 0 {
			w = fw
		}
		if fh := fp.FixedHeight(); fh > 0 {
			h = fh
		}
	}
	if cp, ok := s.widget.(contentSizeProvider); ok {
		cw, ch := cp.contentPreferredSize()
		if w == 0 {
			w = cw
		}
		if h == 0 {
			h = ch
		}
	}
	wb := s.widget.GetBounds()
	if w == 0 {
		w = wb.W
	}
	if h == 0 {
		h = wb.H
	}
	return max(w, 0), max(h, 0)
}

func (s *QScrollArea) scrollBarMetrics() (
	vVis bool, vTrack, vThumb QRect, maxY float32,
	hVis bool, hTrack, hThumb QRect, maxX float32,
	vp QRect,
) {
	bounds := s.GetBounds()
	const borderPad float32 = 1.0
	const sbSize float32 = 10.0

	rawW := max(bounds.W-borderPad*2, 0)
	rawH := max(bounds.H-borderPad*2, 0)
	cw, ch := s.desiredContentSize()

	vVis = ch > rawH && rawH > sbSize
	hVis = cw > rawW && rawW > sbSize
	if vVis && cw > max(rawW-sbSize, 0) {
		hVis = true
	}
	if hVis && ch > max(rawH-sbSize, 0) {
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

	vp = QRect{
		X: bounds.X + borderPad,
		Y: bounds.Y + borderPad,
		W: viewW,
		H: viewH,
	}

	if vVis && viewH > 0 {
		maxY = max(ch-viewH, 0)
		vTrack = QRect{
			X: bounds.X + bounds.W - sbSize - borderPad,
			Y: bounds.Y + borderPad,
			W: sbSize,
			H: viewH,
		}
		thumbH := clampFloat32(vTrack.H*(viewH/ch), 24, vTrack.H)
		ratio := float32(0)
		if maxY > 0 {
			ratio = clampFloat32(s.scrollY/maxY, 0, 1)
		}
		vThumb = QRect{
			X: vTrack.X,
			Y: vTrack.Y + (vTrack.H-thumbH)*ratio,
			W: vTrack.W,
			H: thumbH,
		}
	}

	if hVis && viewW > 0 {
		maxX = max(cw-viewW, 0)
		hTrack = QRect{
			X: bounds.X + borderPad,
			Y: bounds.Y + bounds.H - sbSize - borderPad,
			W: viewW,
			H: sbSize,
		}
		thumbW := clampFloat32(hTrack.W*(viewW/cw), 24, hTrack.W)
		ratio := float32(0)
		if maxX > 0 {
			ratio = clampFloat32(s.scrollX/maxX, 0, 1)
		}
		hThumb = QRect{
			X: hTrack.X + (hTrack.W-thumbW)*ratio,
			Y: hTrack.Y,
			W: thumbW,
			H: hTrack.H,
		}
	}

	return vVis, vTrack, vThumb, maxY, hVis, hTrack, hThumb, maxX, vp
}

func (s *QScrollArea) updateContentGeometry() {
	if s.widget == nil {
		return
	}
	_, _, _, maxY, _, _, _, maxX, vp := s.scrollBarMetrics()
	s.scrollX = clampFloat32(s.scrollX, 0, maxX)
	s.scrollY = clampFloat32(s.scrollY, 0, maxY)

	cw, ch := s.desiredContentSize()
	if s.widgetResizable {
		if cw < vp.W {
			cw = vp.W
		}
		if ch < vp.H {
			ch = vp.H
		}
	}

	s.widget.SetBounds(QRect{
		X: vp.X - s.scrollX,
		Y: vp.Y - s.scrollY,
		W: cw,
		H: ch,
	})
}

func (s *QScrollArea) HandleEvent(event *sdl.Event) bool {
	bounds := s.GetBounds()
	vVis, vTrack, vThumb, vMaxY, hVis, hTrack, hThumb, hMaxX, vp := s.scrollBarMetrics()

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		s.vScrollHovered = vVis && vTrack.Contains(me.X, me.Y)
		s.hScrollHovered = hVis && hTrack.Contains(me.X, me.Y)

		if s.draggingVScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - s.vScrollDragStartY
				s.scrollY = clampFloat32(s.vScrollStartVal+(delta/movable)*vMaxY, 0, vMaxY)
				s.updateContentGeometry()
			}
			return true
		}
		if s.draggingHScroll && hVis {
			if movable := hTrack.W - hThumb.W; movable > 0 {
				delta := me.X - s.hScrollDragStartX
				s.scrollX = clampFloat32(s.hScrollStartVal+(delta/movable)*hMaxX, 0, hMaxX)
				s.updateContentGeometry()
			}
			return true
		}

		if s.widget != nil && vp.Contains(me.X, me.Y) {
			return s.widget.HandleEvent(event)
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button == uint8(sdl.BUTTON_LEFT) {
			if vVis && vTrack.Contains(be.X, be.Y) {
				s.focused = true
				if vThumb.Contains(be.X, be.Y) {
					s.draggingVScroll = true
					s.vScrollDragStartY = be.Y
					s.vScrollStartVal = s.scrollY
				} else if movable := vTrack.H - vThumb.H; movable > 0 {
					ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
					s.scrollY = ratio * vMaxY
					s.draggingVScroll = true
					s.vScrollDragStartY = be.Y
					s.vScrollStartVal = s.scrollY
					s.updateContentGeometry()
				}
				return true
			}

			if hVis && hTrack.Contains(be.X, be.Y) {
				s.focused = true
				if hThumb.Contains(be.X, be.Y) {
					s.draggingHScroll = true
					s.hScrollDragStartX = be.X
					s.hScrollStartVal = s.scrollX
				} else if movable := hTrack.W - hThumb.W; movable > 0 {
					ratio := clampFloat32((be.X-hThumb.W/2-hTrack.X)/movable, 0, 1)
					s.scrollX = ratio * hMaxX
					s.draggingHScroll = true
					s.hScrollDragStartX = be.X
					s.hScrollStartVal = s.scrollX
					s.updateContentGeometry()
				}
				return true
			}

			if bounds.Contains(be.X, be.Y) {
				s.focused = true
				if s.widget != nil && vp.Contains(be.X, be.Y) {
					return s.widget.HandleEvent(event)
				}
				return true
			}
			s.focused = false
		}

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) {
			if s.draggingVScroll || s.draggingHScroll {
				s.draggingVScroll = false
				s.draggingHScroll = false
				return true
			}
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || s.focused {
			// まず内包ウィジェット自体がホイールを消費するか確認（例：中のTextEditやComboBox等）
			if s.widget != nil && vp.Contains(we.MouseX, we.MouseY) && s.widget.HandleEvent(event) {
				return true
			}
			const wheelStep float32 = 36.0
			if (sdl.GetModState() & sdl.KMOD_SHIFT) != 0 {
				s.scrollX = clampFloat32(s.scrollX-we.Y*wheelStep, 0, hMaxX)
			} else {
				s.scrollY = clampFloat32(s.scrollY-we.Y*wheelStep, 0, vMaxY)
				s.scrollX = clampFloat32(s.scrollX+we.X*wheelStep, 0, hMaxX)
			}
			s.updateContentGeometry()
			return true
		}
	}

	if s.widget != nil {
		return s.widget.HandleEvent(event)
	}
	return false
}

func (s *QScrollArea) Draw(renderer *sdl.Renderer) {
	bounds := s.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	// 1. 背景塗りつぶし
	bg := palette.window
	if s.hasBackgroundColor {
		bg = s.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	vVis, vTrack, vThumb, _, hVis, hTrack, hThumb, _, vp := s.scrollBarMetrics()

	// 2. 内包ウィジェットをビューポート領域でクリッピングして描画
	if s.widget != nil && vp.W > 0 && vp.H > 0 {
		prevClip, _ := renderer.ClipRect()
		renderer.SetClipRect(&sdl.Rect{
			X: int32(vp.X),
			Y: int32(vp.Y),
			W: int32(vp.W),
			H: int32(vp.H),
		})
		s.widget.Draw(renderer)
		restoreClip(renderer, prevClip)
	}

	// 3. 縦・横スクロールバーの描画
	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})
		sbCol := palette.scrollbar
		if s.draggingVScroll || s.vScrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}

	if hVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: hTrack.X, Y: hTrack.Y, W: hTrack.W, H: hTrack.H})
		sbCol := palette.scrollbar
		if s.draggingHScroll || s.hScrollHovered {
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
	if s.focused {
		border = palette.accent
	}
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}
