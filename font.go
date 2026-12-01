package qsdl

import (
	"fmt"
	"os"
	"runtime"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/Zyko0/go-sdl3/ttf"
)

type fontManager struct {
	fontPath    string
	defaultSize float32
	cache       map[float32]*ttf.Font
}

func newFontManager(defaultSize float32) (*fontManager, error) {
	path, err := findSystemFontPath()
	if err != nil {
		return nil, err
	}

	fm := &fontManager{
		fontPath:    path,
		defaultSize: defaultSize,
		cache:       make(map[float32]*ttf.Font),
	}

	if _, err := fm.get(defaultSize); err != nil {
		return nil, err
	}

	return fm, nil
}

func (fm *fontManager) get(ptSize float32) (*ttf.Font, error) {
	if ptSize <= 0 {
		ptSize = fm.defaultSize
	}
	if f, ok := fm.cache[ptSize]; ok {
		return f, nil
	}

	font, err := ttf.OpenFont(fm.fontPath, ptSize)
	if err != nil {
		return nil, fmt.Errorf("failed to open font (%s, %.1fpt): %w", fm.fontPath, ptSize, err)
	}
	fm.cache[ptSize] = font
	return font, nil
}

func (fm *fontManager) closeAll() {
	for size, f := range fm.cache {
		f.Close()
		delete(fm.cache, size)
	}
}

func findSystemFontPath() (string, error) {
	var candidates []string

	switch runtime.GOOS {
	case "windows":
		winDir := os.Getenv("WINDIR")
		if winDir == "" {
			winDir = `C:\Windows`
		}
		candidates = []string{
			winDir + `\Fonts\meiryo.ttc`,
			winDir + `\Fonts\YuGothM.ttc`,
			winDir + `\Fonts\YuGothR.ttc`,
			winDir + `\Fonts\msgothic.ttc`,
			winDir + `\Fonts\segoeui.ttf`,
		}
	case "darwin":
		candidates = []string{
			"/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
			"/System/Library/Fonts/AppleSDGothicNeo.ttc",
			"/System/Library/Fonts/Helvetica.ttc",
		}
	default:
		candidates = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/fonts-japanese-gothic.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	return "", fmt.Errorf("no standard system font found on %s", runtime.GOOS)
}

// MeasureText は指定されたフォントで文字列を描画した際の幅と高さ（ピクセル）を返します
func MeasureText(font *ttf.Font, text string) (float32, float32) {
	if font == nil || text == "" {
		if font != nil {
			return 0, float32(font.Height())
		}
		return 0, 0
	}
	w, h, err := font.StringSize(text)
	if err != nil {
		return 0, float32(font.Height())
	}
	return float32(w), float32(h)
}

// ElideTextTTF は実際の描画幅（ピクセル）に基づいて文字列を切り詰め、末尾に "..." を付与します
func ElideTextTTF(font *ttf.Font, text string, maxWidth float32) string {
	if font == nil || text == "" || maxWidth <= 0 {
		return ""
	}
	fullW, _ := MeasureText(font, text)
	if fullW <= maxWidth {
		return text
	}

	ellipsis := "..."
	ellipsisW, _ := MeasureText(font, ellipsis)
	if ellipsisW > maxWidth {
		return ""
	}

	runes := []rune(text)
	// 末尾から1文字ずつ削って収まる長さを探す
	for i := len(runes) - 1; i >= 0; i-- {
		sub := string(runes[:i]) + ellipsis
		w, _ := MeasureText(font, sub)
		if w <= maxWidth {
			return sub
		}
	}
	return ellipsis
}

// RenderText は指定されたフォントと色でテキストを描画し、描画した幅と高さを返します
func RenderText(renderer *sdl.Renderer, font *ttf.Font, text string, x, y float32, color sdl.Color) (float32, float32) {
	if font == nil || text == "" {
		return 0, 0
	}

	surface, err := font.RenderTextBlended(text, color)
	if err != nil || surface == nil {
		return 0, 0
	}
	defer surface.Destroy()

	texture, err := renderer.CreateTextureFromSurface(surface)
	if err != nil || texture == nil {
		return 0, 0
	}
	defer texture.Destroy()

	w := float32(surface.W)
	h := float32(surface.H)
	dst := &sdl.FRect{X: x, Y: y, W: w, H: h}
	renderer.RenderTexture(texture, nil, dst)

	return w, h
}

// QFont は Qt の QFont を再現し、TTFフォントの保持とテキスト計測・描画を担います
type QFont struct {
	ttfFont *ttf.Font
	Path    string
	PtSize  float32
}

// LoadSystemDefaultFont は実行中のOSから標準フォントを探索してロードします
func LoadSystemDefaultFont(ptSize float32) (*QFont, error) {
	candidates := systemFontCandidates()
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			font, err := ttf.OpenFont(path, ptSize)
			if err == nil && font != nil {
				return &QFont{
					ttfFont: font,
					Path:    path,
					PtSize:  ptSize,
				}, nil
			}
		}
	}
	return nil, fmt.Errorf("no suitable system font found on %s", runtime.GOOS)
}

// systemFontCandidates は OS ごとの標準フォント（日本語対応優先）のパス候補を返します
func systemFontCandidates() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{
			`C:\Windows\Fonts\YuGothM.ttc`,  // 游ゴシック Medium
			`C:\Windows\Fonts\meiryo.ttc`,   // メイリオ
			`C:\Windows\Fonts\msgothic.ttc`, // MS ゴシック
			`C:\Windows\Fonts\segoeui.ttf`,  // Segoe UI（英語フォールバック）
		}
	case "darwin":
		return []string{
			"/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
			"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
			"/System/Library/Fonts/Helvetica.ttc",
		}
	default: // linux, freebsd 等
		return []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansJP-Regular.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}
}

// Close はフォントリソースを解放します
func (f *QFont) Close() {
	if f != nil && f.ttfFont != nil {
		f.ttfFont.Close()
		f.ttfFont = nil
	}
}

// MeasureText は指定した文字列の描画サイズ（幅・高さ）をピクセル単位で返します
func (f *QFont) MeasureText(text string) (w, h float32) {
	if f == nil || f.ttfFont == nil || text == "" {
		return 0, 0
	}
	iw, ih, err := f.ttfFont.StringSize(text)
	if err != nil {
		return float32(len([]rune(text))) * 8.0, 8.0
	}
	return float32(iw), float32(ih)
}

// DrawText は指定座標にアンチエイリアス付きのテキストを描画します
func (f *QFont) DrawText(renderer *sdl.Renderer, text string, x, y float32, color sdl.Color) {
	if f == nil || f.ttfFont == nil || text == "" {
		return
	}

	surface, err := f.ttfFont.RenderTextBlended(text, color)
	if err != nil || surface == nil {
		return
	}
	defer surface.Destroy()

	texture, err := renderer.CreateTextureFromSurface(surface)
	if err != nil || texture == nil {
		return
	}
	defer texture.Destroy()

	dst := &sdl.FRect{
		X: x,
		Y: y,
		W: float32(surface.W),
		H: float32(surface.H),
	}
	renderer.RenderTexture(texture, nil, dst)
}
