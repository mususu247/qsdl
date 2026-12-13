package qsdl

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type fontManager struct {
	fontPath string
	baseSize float32
	cache    map[int]*ttf.Font
}

var globalFontManager = &fontManager{
	baseSize: 16,
	cache:    make(map[int]*ttf.Font),
}

func (fm *fontManager) ensureFontPath() string {
	if fm.fontPath != "" {
		return fm.fontPath
	}

	var candidates []string
	switch runtime.GOOS {
	case "windows":
		winDir := os.Getenv("WINDIR")
		if winDir == "" {
			winDir = `C:\Windows`
		}
		candidates = []string{
			winDir + `\Fonts\YuGothM.ttc`,
			winDir + `\Fonts\YuGothR.ttc`,
			winDir + `\Fonts\meiryo.ttc`,
			winDir + `\Fonts\msgothic.ttc`,
			winDir + `\Fonts\segoeui.ttf`,
		}
	case "darwin":
		candidates = []string{
			"/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
			"/Library/Fonts/Arial Unicode.ttf",
			"/System/Library/Fonts/Helvetica.ttc",
		}
	default:
		candidates = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/takao-gothic/TakaoPGothic.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			fm.fontPath = path
			return path
		}
	}
	return ""
}

func (fm *fontManager) setFontPath(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("font file not found: %w", err)
	}
	fm.closeAll()
	fm.fontPath = path
	return nil
}

func (fm *fontManager) setBaseSize(pt float32) {
	if pt > 0 {
		fm.baseSize = pt
	}
}

func (fm *fontManager) fontForSize(pt float32) *ttf.Font {
	if pt <= 0 {
		pt = fm.baseSize
	}
	if pt <= 0 {
		pt = 16
	}
	key := int(pt*10 + 0.5)
	if f, ok := fm.cache[key]; ok && f != nil {
		return f
	}

	path := fm.ensureFontPath()
	if path == "" {
		return nil
	}

	f, err := ttf.OpenFont(path, pt)
	if err != nil || f == nil {
		return nil
	}
	fm.cache[key] = f
	return f
}

func (fm *fontManager) closeAll() {
	for k, f := range fm.cache {
		if f != nil {
			f.Close()
		}
		delete(fm.cache, k)
	}
}

func MeasureText(font *ttf.Font, text string) (float32, float32) {
	if font == nil || text == "" {
		if font != nil {
			return 0, float32(font.Height())
		}
		return 0, 16
	}
	w, h, err := font.StringSize(text)
	if err != nil {
		return float32(len([]rune(text))) * 8, float32(font.Height())
	}
	return float32(w), float32(h)
}

func ElideTextTTF(font *ttf.Font, text string, maxWidth float32) string {
	if font == nil || text == "" || maxWidth <= 0 {
		return ""
	}
	fullW, _ := MeasureText(font, text)
	if fullW <= maxWidth {
		return text
	}

	const ellipsis = "..."
	ellW, _ := MeasureText(font, ellipsis)
	if ellW >= maxWidth {
		return ""
	}

	runes := []rune(text)
	lo, hi := 0, len(runes)
	best := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		cand := string(runes[:mid]) + ellipsis
		w, _ := MeasureText(font, cand)
		if w <= maxWidth {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:best]) + ellipsis
}

func RenderText(renderer *sdl.Renderer, font *ttf.Font, text string, x, y float32, color sdl.Color) {
	if renderer == nil || font == nil || text == "" {
		return
	}

	clean := strings.ReplaceAll(text, "\r", "")
	if clean == "" {
		return
	}

	surf, err := font.RenderTextBlended(clean, color)
	if err != nil || surf == nil {
		return
	}
	defer surf.Destroy()

	tex, err := renderer.CreateTextureFromSurface(surf)
	if err != nil || tex == nil {
		return
	}
	defer tex.Destroy()

	dst := sdl.FRect{
		X: x,
		Y: y,
		W: float32(surf.W),
		H: float32(surf.H),
	}
	renderer.RenderTexture(tex, nil, &dst)
}
