package qsdl

import (
	"fmt"
	"math"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
)

// QProgressBar は処理の進行度を表示するプログレスバーウィジェットです。
type QProgressBar struct {
	QBaseWidget
	Minimum            int
	Maximum            int
	Format             string
	TextVisible        bool
	Orientation        QLayoutDirection
	InvertedAppearance bool
	Enabled            bool

	value int

	ValueChanged QSignal[int]
}

func NewQProgressBar() *QProgressBar {
	return &QProgressBar{
		Minimum:     0,
		Maximum:     100,
		Format:      "%p%",
		TextVisible: true,
		Orientation: QDirectionHorizontal,
		Enabled:     true,
		value:       0,
	}
}

func (p *QProgressBar) Value() int { return p.value }

func (p *QProgressBar) SetRange(minVal, maxVal int) {
	if maxVal < minVal {
		maxVal = minVal
	}
	p.Minimum = minVal
	p.Maximum = maxVal
	if !p.isIndeterminate() {
		p.SetValue(p.value)
	}
}

func (p *QProgressBar) SetMinimum(minVal int) {
	p.Minimum = minVal
	if p.Maximum < minVal {
		p.Maximum = minVal
	}
	if !p.isIndeterminate() {
		p.SetValue(p.value)
	}
}

func (p *QProgressBar) SetMaximum(maxVal int) {
	p.Maximum = maxVal
	if p.Minimum > maxVal {
		p.Minimum = maxVal
	}
	if !p.isIndeterminate() {
		p.SetValue(p.value)
	}
}

func (p *QProgressBar) SetValue(val int) {
	if p.isIndeterminate() {
		p.value = val
		return
	}
	clamped := clampInt(val, p.Minimum, p.Maximum)
	if p.value == clamped {
		return
	}
	p.value = clamped
	p.ValueChanged.Emit(p.value)
}

func (p *QProgressBar) Reset() {
	p.SetValue(p.Minimum)
}

func (p *QProgressBar) SetFormat(format string)           { p.Format = format }
func (p *QProgressBar) SetTextVisible(visible bool)       { p.TextVisible = visible }
func (p *QProgressBar) SetOrientation(o QLayoutDirection) { p.Orientation = o }
func (p *QProgressBar) SetInvertedAppearance(inv bool)    { p.InvertedAppearance = inv }
func (p *QProgressBar) SetEnabled(enabled bool)           { p.Enabled = enabled }

func (p *QProgressBar) isIndeterminate() bool {
	return p.Minimum == 0 && p.Maximum == 0
}

func (p *QProgressBar) ratio() float32 {
	if p.isIndeterminate() {
		return 0
	}
	span := p.Maximum - p.Minimum
	if span <= 0 {
		return 0
	}
	return clampFloat32(float32(p.value-p.Minimum)/float32(span), 0, 1)
}

func (p *QProgressBar) formattedText() string {
	if p.isIndeterminate() {
		return ""
	}
	f := p.Format
	if f == "" {
		f = "%p%"
	}
	pct := int(math.Round(float64(p.ratio() * 100)))
	span := max(p.Maximum-p.Minimum, 0)

	out := strings.ReplaceAll(f, "%p", fmt.Sprintf("%d", pct))
	out = strings.ReplaceAll(out, "%v", fmt.Sprintf("%d", p.value))
	out = strings.ReplaceAll(out, "%m", fmt.Sprintf("%d", span))
	return out
}

func (p *QProgressBar) HandleEvent(_ *sdl.Event) bool {
	return false
}

func (p *QProgressBar) Draw(renderer *sdl.Renderer) {
	bounds := p.GetBounds()
	if bounds.W <= 2 || bounds.H <= 2 {
		return
	}
	palette := currentPalette()

	// 1. 外枠と溝背景（Qt6 Fusion 風角丸ボックス）
	grooveBg := palette.surface
	borderCol := palette.border
	barCol := palette.accent
	if !p.Enabled {
		grooveBg = palette.disabledSurface
		barCol = palette.disabledText
	}
	if p.hasBackgroundColor {
		grooveBg = p.backgroundColor
	}

	drawSoftRoundedRect(
		renderer,
		sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H},
		grooveBg,
		borderCol,
	)

	// 上辺内側に微細な凹み影を入れて溝らしさを表現
	if bounds.W > 4 && bounds.H > 4 {
		prevMode, _ := renderer.DrawBlendMode()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		renderer.SetDrawColor(0, 0, 0, 28)
		renderer.RenderLine(bounds.X+2, bounds.Y+1, bounds.X+bounds.W-3, bounds.Y+1)
		renderer.SetDrawBlendMode(prevMode)
	}

	inner := QRect{
		X: bounds.X + 2,
		Y: bounds.Y + 2,
		W: max(bounds.W-4, 0),
		H: max(bounds.H-4, 0),
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}

	// 2. 進捗バー（チャンク）の領域計算と描画
	var barRect QRect
	if p.isIndeterminate() {
		// 不確定（マーキー）モード：約1.6秒周期で往復スライド
		phase := float64(sdl.Ticks()%1600) / 1600.0
		// 0 -> 1 -> 0 の滑らかな往復運動
		pos := 0.5 - 0.5*math.Cos(phase*2*math.Pi)
		if p.Orientation == QDirectionHorizontal {
			chunkW := max(inner.W*0.28, min(24, inner.W))
			travel := max(inner.W-chunkW, 0)
			barRect = QRect{X: inner.X + float32(pos)*travel, Y: inner.Y, W: chunkW, H: inner.H}
		} else {
			chunkH := max(inner.H*0.28, min(24, inner.H))
			travel := max(inner.H-chunkH, 0)
			barRect = QRect{X: inner.X, Y: inner.Y + float32(pos)*travel, W: inner.W, H: chunkH}
		}
	} else {
		r := p.ratio()
		if p.Orientation == QDirectionHorizontal {
			bw := inner.W * r
			bx := inner.X
			if p.InvertedAppearance {
				bx = inner.X + inner.W - bw
			}
			barRect = QRect{X: bx, Y: inner.Y, W: bw, H: inner.H}
		} else {
			bh := inner.H * r
			// 垂直バーは通常「下から上」へ伸びる
			by := inner.Y + inner.H - bh
			if p.InvertedAppearance {
				by = inner.Y
			}
			barRect = QRect{X: inner.X, Y: by, W: inner.W, H: bh}
		}
	}

	if barRect.W > 0.5 && barRect.H > 0.5 {
		renderer.SetDrawColor(barCol.R, barCol.G, barCol.B, barCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: barRect.X, Y: barRect.Y, W: barRect.W, H: barRect.H})

		// バーの上端に淡い光沢ハイライトを入れて立体感を出す
		if p.Enabled && barRect.W > 2 && barRect.H > 3 {
			prevMode, _ := renderer.DrawBlendMode()
			renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
			renderer.SetDrawColor(255, 255, 255, 55)
			renderer.RenderLine(barRect.X+1, barRect.Y, barRect.X+barRect.W-2, barRect.Y)
			renderer.SetDrawBlendMode(prevMode)
		}
	}

	// 3. 中央テキスト描画（バー上は反転文字色、溝上は通常文字色で2色切り抜き描画）
	if !p.TextVisible || p.Orientation != QDirectionHorizontal {
		return
	}
	label := p.formattedText()
	if label == "" {
		return
	}
	font := p.ResolveFont()
	if font == nil {
		return
	}

	dispText := ElideTextTTF(font, label, max(inner.W-8, 0))
	tw, th := MeasureText(font, dispText)
	tx := inner.X + (inner.W-tw)/2
	ty := inner.Y + (inner.H-th)/2

	baseCol := palette.text
	if !p.Enabled {
		baseCol = palette.disabledText
	}
	if p.hasTextColor {
		baseCol = p.textColor
	}

	invCol := selectionTextColor()
	if !p.Enabled {
		invCol = palette.surface
	}

	prevClip, _ := renderer.ClipRect()

	// まず全体クリップで通常文字色を描画
	renderer.SetClipRect(&sdl.Rect{
		X: int32(inner.X),
		Y: int32(inner.Y),
		W: int32(inner.W),
		H: int32(inner.H),
	})
	RenderText(renderer, font, dispText, tx, ty, baseCol)

	// 次に進捗バーの範囲だけでクリップして反転文字色を上書き描画
	if barRect.W > 0.5 && barRect.H > 0.5 {
		renderer.SetClipRect(&sdl.Rect{
			X: int32(barRect.X),
			Y: int32(barRect.Y),
			W: int32(barRect.W),
			H: int32(barRect.H),
		})
		RenderText(renderer, font, dispText, tx, ty, invCol)
	}

	restoreClip(renderer, prevClip)
}
