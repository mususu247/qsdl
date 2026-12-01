package qsdl

import (
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

// QAlignment は Qt の Qt::Alignment に相当する配置フラグです
type QAlignment int

const (
	AlignLeft    QAlignment = 1 << iota // 左寄せ
	AlignHCenter                        // 左右中央
	AlignRight                          // 右寄せ
	AlignTop                            // 上寄せ
	AlignVCenter                        // 上下中央
	AlignBottom                         // 下寄せ

	AlignCenter = AlignHCenter | AlignVCenter
)

// QLabel は Qt の QLabel（テキスト表示ウィジェット）を再現します
type QLabel struct {
	QBaseWidget
	Text      string
	Alignment QAlignment
	WordWrap  bool
	Color     sdl.Color

	hasCustomColor bool
	padding        float32
}

// NewQLabel は指定したテキストを持つ QLabel を生成します
func NewQLabel(text string) *QLabel {
	return &QLabel{
		Text:      text,
		Alignment: AlignLeft | AlignVCenter,
		Color:     sdl.Color{R: 30, G: 30, B: 30, A: 255},
		padding:   4.0,
	}
}

func (l *QLabel) SetText(text string) {
	l.Text = text
}

func (l *QLabel) SetAlignment(align QAlignment) {
	l.Alignment = align
}

func (l *QLabel) SetWordWrap(wrap bool) {
	l.WordWrap = wrap
}

func (l *QLabel) SetColor(r, g, b, a uint8) {
	l.Color = sdl.Color{R: r, G: g, B: b, A: a}
	l.hasCustomColor = true
	l.SetTextColor(r, g, b, a)
}

func (l *QLabel) ClearTextColor() {
	l.QBaseWidget.ClearTextColor()
	l.Color = sdl.Color{R: 30, G: 30, B: 30, A: 255}
	l.hasCustomColor = false
}

func (l *QLabel) SetPadding(pad float32) {
	l.padding = pad
}

func (l *QLabel) Draw(renderer *sdl.Renderer) {
	bounds := l.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	// 1. 背景色の描画（設定されている場合のみ）
	if l.hasBackgroundColor {
		renderer.SetDrawColor(l.backgroundColor.R, l.backgroundColor.G, l.backgroundColor.B, l.backgroundColor.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	if l.Text == "" {
		return
	}

	font := l.ResolveFont()
	if font == nil {
		return
	}

	innerW := bounds.W - l.padding*2
	innerH := bounds.H - l.padding*2
	if innerW <= 0 || innerH <= 0 {
		return
	}

	prevClip, _ := renderer.ClipRect()
	renderer.SetClipRect(&sdl.Rect{
		X: int32(bounds.X + l.padding),
		Y: int32(bounds.Y + l.padding),
		W: int32(innerW),
		H: int32(innerH),
	})

	// 2. 表示する行リストの生成（改行分割および WordWrap）
	lines := l.buildLines(font, innerW)
	lineH := float32(font.Height())
	lineSpacing := float32(2.0)
	totalTextH := float32(len(lines))*lineH + float32(len(lines)-1)*lineSpacing

	// 3. 垂直方向の開始Y座標の決定
	var startY float32
	switch {
	case (l.Alignment & AlignTop) != 0:
		startY = bounds.Y + l.padding
	case (l.Alignment & AlignBottom) != 0:
		startY = bounds.Y + bounds.H - l.padding - totalTextH
	default: // AlignVCenter
		startY = bounds.Y + (bounds.H-totalTextH)/2
	}

	// 4. 各行を水平アライメントに合わせて描画
	textColor := currentPalette().text
	if l.hasTextColor {
		textColor = l.textColor
	} else if l.hasCustomColor || l.Color != (sdl.Color{R: 30, G: 30, B: 30, A: 255}) {
		textColor = l.Color
	}
	curY := startY
	for _, line := range lines {
		if line != "" {
			lineW, _ := MeasureText(font, line)
			var drawX float32
			switch {
			case (l.Alignment & AlignHCenter) != 0:
				drawX = bounds.X + (bounds.W-lineW)/2
			case (l.Alignment & AlignRight) != 0:
				drawX = bounds.X + bounds.W - l.padding - lineW
			default: // AlignLeft
				drawX = bounds.X + l.padding
			}
			RenderText(renderer, font, line, drawX, curY, textColor)
		}
		curY += lineH + lineSpacing
	}

	restoreClip(renderer, prevClip)
}

func (l *QLabel) buildLines(font *ttf.Font, maxWidth float32) []string {
	rawLines := strings.Split(l.Text, "\n")
	if !l.WordWrap {
		return rawLines
	}

	var wrapped []string
	for _, raw := range rawLines {
		if raw == "" {
			wrapped = append(wrapped, "")
			continue
		}
		runes := []rune(raw)
		start := 0
		for start < len(runes) {
			end := start + 1
			for end <= len(runes) {
				w, _ := MeasureText(font, string(runes[start:end]))
				if w > maxWidth && end > start+1 {
					end--
					break
				}
				end++
			}
			if end > len(runes) {
				end = len(runes)
			}
			wrapped = append(wrapped, string(runes[start:end]))
			start = end
		}
	}
	return wrapped
}
