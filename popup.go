package qsdl

import (
	"fmt"

	"github.com/Zyko0/go-sdl3/sdl"
)

type QPopupContent interface {
	HandlePopupEvent(event *sdl.Event) bool
	DrawPopup(renderer *sdl.Renderer, localBounds QRect)
	OnPopupClosed()
}

type QPopupWindow struct {
	owner       *QWindow
	parentPopup *QPopupWindow
	sdlWindow   *sdl.Window
	sdlRenderer *sdl.Renderer
	content     QPopupContent
	width       int32
	height      int32
}

func NewQPopupWindow(owner *QWindow, parentPopup *QPopupWindow, relX, relY, width, height int32, content QPopupContent) (*QPopupWindow, error) {
	if owner == nil || owner.sdlWindow == nil || content == nil || width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid popup parameters")
	}

	parentSDL := owner.sdlWindow
	if parentPopup != nil && parentPopup.sdlWindow != nil {
		parentSDL = parentPopup.sdlWindow
	}

	pw, err := parentSDL.CreatePopup(
		relX, relY, width, height,
		sdl.WINDOW_POPUP_MENU|sdl.WINDOW_BORDERLESS|sdl.WINDOW_ALWAYS_ON_TOP,
	)
	if err != nil {
		return nil, err
	}

	pr, err := pw.CreateRenderer("")
	if err != nil {
		pw.Destroy()
		return nil, err
	}

	pw.Show()

	p := &QPopupWindow{
		owner:       owner,
		parentPopup: parentPopup,
		sdlWindow:   pw,
		sdlRenderer: pr,
		content:     content,
		width:       width,
		height:      height,
	}

	if app := QApp(); app != nil {
		app.pushPopup(p)
	}
	return p, nil
}

func (p *QPopupWindow) sdlWindowID() sdl.WindowID {
	if p.sdlWindow == nil {
		return 0
	}
	id, _ := p.sdlWindow.ID()
	return id
}

func (p *QPopupWindow) SetPositionAndSize(relX, relY, width, height int32) {
	if p.sdlWindow == nil || width <= 0 || height <= 0 {
		return
	}
	p.sdlWindow.SetPosition(relX, relY)
	if p.width != width || p.height != height {
		p.sdlWindow.SetSize(width, height)
		p.width = width
		p.height = height
	}
}

func (p *QPopupWindow) ContainsScreenPoint(sx, sy int32) bool {
	if p.sdlWindow == nil {
		return false
	}
	px, py, err := p.sdlWindow.Position()
	if err != nil {
		return false
	}
	return sx >= px && sx < px+p.width && sy >= py && sy < py+p.height
}

func (p *QPopupWindow) Close() {
	if app := QApp(); app != nil {
		app.closePopupAndChildren(p)
	} else {
		p.destroy()
	}
}

func (p *QPopupWindow) handleWindowEvent(event *sdl.Event) bool {
	if p.content != nil {
		return p.content.HandlePopupEvent(event)
	}
	return false
}

func (p *QPopupWindow) renderFrame() {
	if p.sdlRenderer == nil || p.content == nil {
		return
	}
	bg := currentPalette().menu
	p.sdlRenderer.SetDrawColor(bg.R, bg.G, bg.B, 255)
	p.sdlRenderer.Clear()

	p.content.DrawPopup(p.sdlRenderer, QRect{X: 0, Y: 0, W: float32(p.width), H: float32(p.height)})
	p.sdlRenderer.Present()
}

func (p *QPopupWindow) destroy() {
	if p.content != nil {
		c := p.content
		p.content = nil
		c.OnPopupClosed()
	}
	if p.sdlRenderer != nil {
		p.sdlRenderer.Destroy()
		p.sdlRenderer = nil
	}
	if p.sdlWindow != nil {
		p.sdlWindow.Destroy()
		p.sdlWindow = nil
	}
}
