package qsdl

import (
	"os/exec"
	"runtime"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type tbSpan struct {
	text      string
	href      string
	isHeading bool
	isBold    bool
}

type tbVisualLine struct {
	spans      []tbSpan
	height     float32
	isHeading  bool
	isRule     bool
	plainStart int
	plainEnd   int
}

type tbLinkHit struct {
	rect QRect
	href string
}

// QTextBrowser はリンク・簡易マークダウン・履歴移動に対応したリッチテキスト閲覧ウィジェットです。
type QTextBrowser struct {
	QBaseWidget
	OpenExternalLinks bool

	rawText      string
	isMarkdown   bool
	source       string
	history      []string
	historyIndex int

	scrollY          float32
	draggingScroll   bool
	scrollDragStartY float32
	scrollStartVal   float32
	scrollHovered    bool

	focused     bool
	hoveredHref string
	linkHits    []tbLinkHit
	cursorHand  *sdl.Cursor
	cursorDef   *sdl.Cursor
	handActive  bool

	// テキスト選択（コピー用）
	plainRunes   []rune
	selStart     int
	selEnd       int
	draggingText bool

	AnchorClicked     QSignal[string]
	SourceChanged     QSignal[string]
	BackwardAvailable QSignal[bool]
	ForwardAvailable  QSignal[bool]
}

func NewQTextBrowser() *QTextBrowser {
	cHand, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_POINTER)
	cDef, _ := sdl.CreateSystemCursor(sdl.SYSTEM_CURSOR_DEFAULT)
	return &QTextBrowser{
		historyIndex: -1,
		cursorHand:   cHand,
		cursorDef:    cDef,
		selStart:     -1,
		selEnd:       -1,
	}
}

func (tb *QTextBrowser) Source() string              { return tb.source }
func (tb *QTextBrowser) ToPlainText() string         { return string(tb.plainRunes) }
func (tb *QTextBrowser) SetOpenExternalLinks(v bool) { tb.OpenExternalLinks = v }
func (tb *QTextBrowser) IsBackwardAvailable() bool   { return tb.historyIndex > 0 }
func (tb *QTextBrowser) IsForwardAvailable() bool {
	return tb.historyIndex >= 0 && tb.historyIndex < len(tb.history)-1
}

func (tb *QTextBrowser) SetPlainText(text string) {
	tb.rawText = text
	tb.isMarkdown = false
	tb.scrollY = 0
	tb.selStart, tb.selEnd = -1, -1
	tb.rebuildPlainRunes()
}

// SetMarkdown は見出し(#)・太字(**)・リンク([text](url))・区切り線(---)を含むテキストを表示します。
func (tb *QTextBrowser) SetMarkdown(md string) {
	tb.rawText = md
	tb.isMarkdown = true
	tb.scrollY = 0
	tb.selStart, tb.selEnd = -1, -1
	tb.rebuildPlainRunes()
}

func (tb *QTextBrowser) SetSource(url string) {
	if tb.source == url {
		return
	}
	if tb.historyIndex < len(tb.history)-1 {
		tb.history = tb.history[:tb.historyIndex+1]
	}
	tb.history = append(tb.history, url)
	tb.historyIndex = len(tb.history) - 1
	tb.source = url
	tb.scrollY = 0
	tb.emitHistorySignals()
	tb.SourceChanged.Emit(url)
}

func (tb *QTextBrowser) Backward() {
	if !tb.IsBackwardAvailable() {
		return
	}
	tb.historyIndex--
	tb.source = tb.history[tb.historyIndex]
	tb.scrollY = 0
	tb.emitHistorySignals()
	tb.SourceChanged.Emit(tb.source)
}

func (tb *QTextBrowser) Forward() {
	if !tb.IsForwardAvailable() {
		return
	}
	tb.historyIndex++
	tb.source = tb.history[tb.historyIndex]
	tb.scrollY = 0
	tb.emitHistorySignals()
	tb.SourceChanged.Emit(tb.source)
}

func (tb *QTextBrowser) Home() {
	if len(tb.history) == 0 {
		tb.scrollY = 0
		return
	}
	tb.historyIndex = 0
	tb.source = tb.history[0]
	tb.scrollY = 0
	tb.emitHistorySignals()
	tb.SourceChanged.Emit(tb.source)
}

func (tb *QTextBrowser) emitHistorySignals() {
	tb.BackwardAvailable.Emit(tb.IsBackwardAvailable())
	tb.ForwardAvailable.Emit(tb.IsForwardAvailable())
}

func (tb *QTextBrowser) rebuildPlainRunes() {
	lines := tb.parseBlocks()
	var sb strings.Builder
	for i, ln := range lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		for _, sp := range ln.spans {
			sb.WriteString(sp.text)
		}
	}
	tb.plainRunes = []rune(sb.String())
}

// parseInlineSpans は [表示名](URL) と **太字** をスパン列に分解します。
func parseInlineSpans(line string, isHeading bool) []tbSpan {
	var spans []tbSpan
	rem := line
	for len(rem) > 0 {
		linkIdx := strings.Index(rem, "[")
		boldIdx := strings.Index(rem, "**")

		nextIdx := -1
		mode := 0 // 1:link, 2:bold
		if linkIdx >= 0 && (boldIdx < 0 || linkIdx < boldIdx) {
			nextIdx = linkIdx
			mode = 1
		} else if boldIdx >= 0 {
			nextIdx = boldIdx
			mode = 2
		}

		if nextIdx < 0 {
			spans = append(spans, tbSpan{text: rem, isHeading: isHeading})
			break
		}
		if nextIdx > 0 {
			spans = append(spans, tbSpan{text: rem[:nextIdx], isHeading: isHeading})
			rem = rem[nextIdx:]
		}

		if mode == 1 {
			closeBracket := strings.Index(rem, "](")
			closeParen := -1
			if closeBracket > 0 {
				closeParen = strings.Index(rem[closeBracket+2:], ")")
			}
			if closeBracket > 0 && closeParen >= 0 {
				label := rem[1:closeBracket]
				href := rem[closeBracket+2 : closeBracket+2+closeParen]
				spans = append(spans, tbSpan{text: label, href: href, isHeading: isHeading})
				rem = rem[closeBracket+2+closeParen+1:]
				continue
			}
			spans = append(spans, tbSpan{text: "[", isHeading: isHeading})
			rem = rem[1:]
		} else {
			endBold := strings.Index(rem[2:], "**")
			if endBold >= 0 {
				boldText := rem[2 : 2+endBold]
				spans = append(spans, tbSpan{text: boldText, isHeading: isHeading, isBold: true})
				rem = rem[2+endBold+2:]
				continue
			}
			spans = append(spans, tbSpan{text: "**", isHeading: isHeading})
			rem = rem[2:]
		}
	}
	return spans
}

func (tb *QTextBrowser) parseBlocks() []tbVisualLine {
	normalized := strings.ReplaceAll(tb.rawText, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	var out []tbVisualLine

	for _, rl := range rawLines {
		if !tb.isMarkdown {
			out = append(out, tbVisualLine{spans: []tbSpan{{text: rl}}})
			continue
		}
		trimmed := strings.TrimSpace(rl)
		if trimmed == "---" || trimmed == "***" {
			out = append(out, tbVisualLine{isRule: true})
			continue
		}
		if strings.HasPrefix(rl, "### ") {
			out = append(out, tbVisualLine{spans: parseInlineSpans(rl[4:], true), isHeading: true})
		} else if strings.HasPrefix(rl, "## ") {
			out = append(out, tbVisualLine{spans: parseInlineSpans(rl[3:], true), isHeading: true})
		} else if strings.HasPrefix(rl, "# ") {
			out = append(out, tbVisualLine{spans: parseInlineSpans(rl[2:], true), isHeading: true})
		} else if strings.HasPrefix(rl, "- ") || strings.HasPrefix(rl, "* ") {
			out = append(out, tbVisualLine{spans: parseInlineSpans("  • "+rl[2:], false)})
		} else {
			out = append(out, tbVisualLine{spans: parseInlineSpans(rl, false)})
		}
	}
	return out
}

func openExternalURL(url string) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func (tb *QTextBrowser) wrapVisualLines(font *ttf.Font, availW float32) ([]tbVisualLine, float32) {
	blocks := tb.parseBlocks()
	if font == nil || availW <= 16 {
		return nil, 0
	}

	baseH := float32(font.Height()) + 5
	headH := baseH + 8
	var wrapped []tbVisualLine
	var totalH float32
	runeCursor := 0

	for bIdx, blk := range blocks {
		if bIdx > 0 {
			runeCursor++ // '\n'
		}
		if blk.isRule {
			wrapped = append(wrapped, tbVisualLine{isRule: true, height: 14, plainStart: runeCursor, plainEnd: runeCursor})
			totalH += 14
			continue
		}

		lh := baseH
		if blk.isHeading {
			lh = headH
		}

		if len(blk.spans) == 0 || (len(blk.spans) == 1 && blk.spans[0].text == "") {
			wrapped = append(wrapped, tbVisualLine{height: lh * 0.7, plainStart: runeCursor, plainEnd: runeCursor})
			totalH += lh * 0.7
			continue
		}

		var curSpans []tbSpan
		curW := float32(0)
		lineStart := runeCursor

		flushLine := func() {
			wrapped = append(wrapped, tbVisualLine{
				spans:      curSpans,
				height:     lh,
				isHeading:  blk.isHeading,
				plainStart: lineStart,
				plainEnd:   runeCursor,
			})
			totalH += lh
			curSpans = nil
			curW = 0
			lineStart = runeCursor
		}

		for _, sp := range blk.spans {
			runes := []rune(sp.text)
			segStart := 0
			for i := 0; i < len(runes); i++ {
				chW, _ := MeasureText(font, string(runes[i]))
				if curW+chW > availW && (curW > 0 || i > segStart) {
					if i > segStart {
						curSpans = append(curSpans, tbSpan{
							text:      string(runes[segStart:i]),
							href:      sp.href,
							isHeading: sp.isHeading,
							isBold:    sp.isBold,
						})
					}
					flushLine()
					segStart = i
				}
				curW += chW
				runeCursor++
			}
			if segStart < len(runes) {
				curSpans = append(curSpans, tbSpan{
					text:      string(runes[segStart:]),
					href:      sp.href,
					isHeading: sp.isHeading,
					isBold:    sp.isBold,
				})
			}
		}
		flushLine()
	}

	return wrapped, totalH
}

func (tb *QTextBrowser) updateHandCursor(active bool) {
	if active && !tb.handActive {
		if tb.cursorHand != nil {
			sdl.SetCursor(tb.cursorHand)
			tb.handActive = true
		}
	} else if !active && tb.handActive {
		if tb.cursorDef != nil {
			sdl.SetCursor(tb.cursorDef)
		}
		tb.handActive = false
	}
}

func (tb *QTextBrowser) linkAt(px, py float32) string {
	for _, hit := range tb.linkHits {
		if hit.rect.Contains(px, py) {
			return hit.href
		}
	}
	return ""
}

func (tb *QTextBrowser) scrollBarMetrics(totalH float32) (vVis bool, track, thumb QRect, maxY float32) {
	bounds := tb.GetBounds()
	const padY float32 = 8
	const sbW float32 = 10
	viewH := max(bounds.H-padY*2, 0)
	if totalH <= viewH || viewH <= 0 {
		return false, QRect{}, QRect{}, 0
	}
	maxY = totalH - viewH
	track = QRect{
		X: bounds.X + bounds.W - sbW - 2,
		Y: bounds.Y + 2,
		W: sbW,
		H: max(bounds.H-4, 0),
	}
	thumbH := clampFloat32(track.H*(viewH/totalH), 24, track.H)
	ratio := clampFloat32(tb.scrollY/maxY, 0, 1)
	thumb = QRect{
		X: track.X,
		Y: track.Y + (track.H-thumbH)*ratio,
		W: track.W,
		H: thumbH,
	}
	return true, track, thumb, maxY
}

func (tb *QTextBrowser) HandleEvent(event *sdl.Event) bool {
	bounds := tb.GetBounds()
	font := tb.ResolveFont()
	const padX float32 = 12
	_, totalH := tb.wrapVisualLines(font, max(bounds.W-padX*2-14, 0))
	vVis, vTrack, vThumb, vMaxY := tb.scrollBarMetrics(totalH)

	switch event.Type {
	case sdl.EVENT_MOUSE_MOTION:
		me := event.MouseMotionEvent()
		tb.scrollHovered = vVis && vTrack.Contains(me.X, me.Y)

		if tb.draggingScroll && vVis {
			if movable := vTrack.H - vThumb.H; movable > 0 {
				delta := me.Y - tb.scrollDragStartY
				tb.scrollY = clampFloat32(tb.scrollStartVal+(delta/movable)*vMaxY, 0, vMaxY)
			}
			return true
		}

		if bounds.Contains(me.X, me.Y) {
			tb.hoveredHref = tb.linkAt(me.X, me.Y)
			tb.updateHandCursor(tb.hoveredHref != "")
		} else {
			tb.hoveredHref = ""
			tb.updateHandCursor(false)
		}
		return false

	case sdl.EVENT_MOUSE_BUTTON_DOWN:
		be := event.MouseButtonEvent()
		if be.Button != uint8(sdl.BUTTON_LEFT) {
			return false
		}
		if vVis && vTrack.Contains(be.X, be.Y) {
			tb.focused = true
			if vThumb.Contains(be.X, be.Y) {
				tb.draggingScroll = true
				tb.scrollDragStartY = be.Y
				tb.scrollStartVal = tb.scrollY
			} else if movable := vTrack.H - vThumb.H; movable > 0 {
				ratio := clampFloat32((be.Y-vThumb.H/2-vTrack.Y)/movable, 0, 1)
				tb.scrollY = ratio * vMaxY
				tb.draggingScroll = true
				tb.scrollDragStartY = be.Y
				tb.scrollStartVal = tb.scrollY
			}
			return true
		}

		if bounds.Contains(be.X, be.Y) {
			tb.focused = true
			if href := tb.linkAt(be.X, be.Y); href != "" {
				tb.AnchorClicked.Emit(href)
				if tb.OpenExternalLinks {
					openExternalURL(href)
				}
				return true
			}
			tb.selStart, tb.selEnd = -1, -1
			return true
		}
		tb.focused = false

	case sdl.EVENT_MOUSE_BUTTON_UP:
		if event.MouseButtonEvent().Button == uint8(sdl.BUTTON_LEFT) && tb.draggingScroll {
			tb.draggingScroll = false
			return true
		}

	case sdl.EVENT_MOUSE_WHEEL:
		we := event.MouseWheelEvent()
		if bounds.Contains(we.MouseX, we.MouseY) || tb.focused {
			tb.scrollY = clampFloat32(tb.scrollY-we.Y*36, 0, vMaxY)
			return true
		}

	case sdl.EVENT_KEY_DOWN:
		if !tb.focused {
			return false
		}
		ke := event.KeyboardEvent()
		ctrl := (ke.Mod & sdl.KMOD_CTRL) != 0
		if ctrl {
			switch ke.Key {
			case sdl.K_A:
				if len(tb.plainRunes) > 0 {
					tb.selStart = 0
					tb.selEnd = len(tb.plainRunes)
				}
				return true
			case sdl.K_C:
				if tb.selStart >= 0 && tb.selEnd > tb.selStart && tb.selEnd <= len(tb.plainRunes) {
					sdl.SetClipboardText(string(tb.plainRunes[tb.selStart:tb.selEnd]))
				}
				return true
			}
		}
		switch ke.Key {
		case sdl.K_UP:
			tb.scrollY = clampFloat32(tb.scrollY-28, 0, vMaxY)
			return true
		case sdl.K_DOWN:
			tb.scrollY = clampFloat32(tb.scrollY+28, 0, vMaxY)
			return true
		case sdl.K_PAGEUP:
			tb.scrollY = clampFloat32(tb.scrollY-bounds.H*0.8, 0, vMaxY)
			return true
		case sdl.K_PAGEDOWN:
			tb.scrollY = clampFloat32(tb.scrollY+bounds.H*0.8, 0, vMaxY)
			return true
		case sdl.K_HOME:
			tb.scrollY = 0
			return true
		case sdl.K_END:
			tb.scrollY = vMaxY
			return true
		}
	}
	return false
}

func (tb *QTextBrowser) Draw(renderer *sdl.Renderer) {
	bounds := tb.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	palette := currentPalette()

	// 1. 背景
	bg := palette.surface
	if tb.hasBackgroundColor {
		bg = tb.backgroundColor
	}
	renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
	renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})

	tb.linkHits = tb.linkHits[:0]
	font := tb.ResolveFont()
	const padX float32 = 12
	const padY float32 = 8

	// まずスクロールバー有無を仮算出して折り返し幅を決める
	_, approxH := tb.wrapVisualLines(font, max(bounds.W-padX*2-14, 0))
	vVis, _, _, vMaxY := tb.scrollBarMetrics(approxH)
	tb.scrollY = clampFloat32(tb.scrollY, 0, vMaxY)

	rightMargin := padX
	if vVis {
		rightMargin = padX + 12
	}
	availW := max(bounds.W-padX-rightMargin, 0)
	lines, totalH := tb.wrapVisualLines(font, availW)
	vVis, vTrack, vThumb, vMaxY := tb.scrollBarMetrics(totalH)
	tb.scrollY = clampFloat32(tb.scrollY, 0, vMaxY)

	if font != nil && availW > 0 && bounds.H > padY*2 {
		prevClip, _ := renderer.ClipRect()
		viewRect := sdl.Rect{
			X: int32(bounds.X + 2),
			Y: int32(bounds.Y + padY),
			W: int32(max(bounds.W-4, 0)),
			H: int32(max(bounds.H-padY*2, 0)),
		}
		renderer.SetClipRect(&viewRect)

		fontH := float32(font.Height())
		curY := bounds.Y + padY - tb.scrollY
		hasSel := tb.selStart >= 0 && tb.selEnd > tb.selStart

		for _, ln := range lines {
			if curY+ln.height < bounds.Y {
				curY += ln.height
				continue
			}
			if curY > bounds.Y+bounds.H {
				break
			}

			if ln.isRule {
				ry := curY + ln.height/2
				renderer.SetDrawColor(palette.border.R, palette.border.G, palette.border.B, palette.border.A)
				renderer.RenderLine(bounds.X+padX, ry, bounds.X+padX+availW, ry)
				curY += ln.height
				continue
			}

			textY := curY + (ln.height-fontH)/2

			// 全選択ハイライト背景
			if hasSel && tb.selEnd > ln.plainStart && tb.selStart < ln.plainEnd {
				renderer.SetDrawColor(palette.accent.R, palette.accent.G, palette.accent.B, 255)
				renderer.RenderFillRect(&sdl.FRect{X: bounds.X + padX, Y: textY, W: availW, H: fontH})
			}

			curX := bounds.X + padX
			for _, sp := range ln.spans {
				if sp.text == "" {
					continue
				}
				sw, _ := MeasureText(font, sp.text)

				tc := palette.text
				if hasSel {
					tc = selectionTextColor()
				} else if sp.href != "" {
					tc = palette.accent
				} else if sp.isHeading || sp.isBold {
					tc = palette.text
				} else if tb.hasTextColor {
					tc = tb.textColor
				}

				RenderText(renderer, font, sp.text, curX, textY, tc)

				// 見出し・太字の疑似ボールド（+0.6px重ね描き）
				if sp.isHeading || sp.isBold {
					RenderText(renderer, font, sp.text, curX+0.6, textY, tc)
				}

				// ハイパーリンクの下線とヒット矩形登録
				if sp.href != "" {
					underY := textY + fontH - 1
					renderer.SetDrawColor(tc.R, tc.G, tc.B, tc.A)
					renderer.RenderLine(curX, underY, curX+sw, underY)
					if tb.hoveredHref == sp.href {
						renderer.RenderLine(curX, underY+1, curX+sw, underY+1)
					}

					hitTop := max(textY, bounds.Y+padY)
					hitBot := min(textY+fontH, bounds.Y+bounds.H-padY)
					if hitBot > hitTop {
						tb.linkHits = append(tb.linkHits, tbLinkHit{
							rect: QRect{X: curX, Y: hitTop, W: sw, H: hitBot - hitTop},
							href: sp.href,
						})
					}
				}

				curX += sw
			}

			curY += ln.height
		}

		restoreClip(renderer, prevClip)
	}

	// 2. 縦スクロールバー
	if vVis {
		renderer.SetDrawColor(palette.window.R, palette.window.G, palette.window.B, 255)
		renderer.RenderFillRect(&sdl.FRect{X: vTrack.X, Y: vTrack.Y, W: vTrack.W, H: vTrack.H})

		sbCol := palette.scrollbar
		if tb.draggingScroll || tb.scrollHovered {
			sbCol = palette.hoverBorder
		}
		renderer.SetDrawColor(sbCol.R, sbCol.G, sbCol.B, sbCol.A)
		renderer.RenderFillRect(&sdl.FRect{X: vThumb.X + 1, Y: vThumb.Y, W: vThumb.W - 2, H: vThumb.H})
	}
	// 3. 外枠線
	border := palette.border
	if tb.focused {
		border = palette.accent
	}
	renderer.SetDrawColor(border.R, border.G, border.B, border.A)
	renderer.RenderRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
}
