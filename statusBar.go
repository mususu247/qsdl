package qsdl

import (
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
)

// QStatusBar は Qt の QStatusBar に相当するステータス表示ウィジェットです。
type QStatusBar struct {
	QBaseWidget
	message   string
	expiresAt time.Time

	MessageChanged QSignal[string]
}

func NewQStatusBar() *QStatusBar {
	return &QStatusBar{}
}

// ShowMessage はメッセージを表示します。正の timeoutMs を指定すると、そのミリ秒後に消去します。
func (s *QStatusBar) ShowMessage(message string, timeoutMs ...int) {
	s.expiresAt = time.Time{}
	if len(timeoutMs) > 0 && timeoutMs[0] > 0 {
		s.expiresAt = time.Now().Add(time.Duration(timeoutMs[0]) * time.Millisecond)
	}
	if s.message == message {
		return
	}
	s.message = message
	s.MessageChanged.Emit(message)
}

// ClearMessage は現在のメッセージを消去します。
func (s *QStatusBar) ClearMessage() {
	s.expiresAt = time.Time{}
	if s.message == "" {
		return
	}
	s.message = ""
	s.MessageChanged.Emit("")
}

// CurrentMessage は現在表示中のメッセージを返します。
func (s *QStatusBar) CurrentMessage() string {
	s.expireMessage()
	return s.message
}

func (s *QStatusBar) expireMessage() {
	if !s.expiresAt.IsZero() && !time.Now().Before(s.expiresAt) {
		s.ClearMessage()
	}
}

func (s *QStatusBar) HandleEvent(_ *sdl.Event) bool {
	return false
}

func (s *QStatusBar) Draw(renderer *sdl.Renderer) {
	bounds := s.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	s.expireMessage()
	palette := currentPalette()
	background := palette.status
	border := palette.statusBorder
	textColor := palette.text
	if s.hasBackgroundColor {
		background = s.backgroundColor
		border = sdl.Color{
			R: uint8(uint16(background.R) * 3 / 4),
			G: uint8(uint16(background.G) * 3 / 4),
			B: uint8(uint16(background.B) * 3 / 4),
			A: background.A,
		}
		textColor = statusBarTextColor(background)
	}
	if s.hasTextColor {
		textColor = s.textColor
	}
	renderer.SetDrawColor(background.R, background.G, background.B, background.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderLine(bounds.X, bounds.Y, bounds.X+bounds.W, bounds.Y)

	if s.message == "" {
		return
	}
	font := s.ResolveFont()
	if font == nil {
		return
	}

	const padding float32 = 8
	innerW := bounds.W - padding*2
	if innerW <= 0 {
		return
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + padding),
		Y: int32(bounds.Y + 1),
		W: int32(innerW),
		H: int32(bounds.H - 1),
	})
	_, textH := MeasureText(font, s.message)
	textY := bounds.Y + (bounds.H-textH)/2
	RenderText(renderer, font, s.message, bounds.X+padding, textY, textColor)
	restoreClip(renderer, prevClip)
}

func statusBarTextColor(background sdl.Color) sdl.Color {
	luminance := 299*uint32(background.R) + 587*uint32(background.G) + 114*uint32(background.B)
	if luminance >= 150_000 {
		return sdl.Color{R: 32, G: 33, B: 36, A: 255}
	}
	return sdl.Color{R: 255, G: 255, B: 255, A: 255}
}
