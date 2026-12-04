package qsdl

import "github.com/Zyko0/go-sdl3/sdl"

type qThemePalette struct {
	window          sdl.Color
	surface         sdl.Color
	disabledSurface sdl.Color
	text            sdl.Color
	disabledText    sdl.Color
	placeholder     sdl.Color
	border          sdl.Color
	hoverBorder     sdl.Color
	accent          sdl.Color
	selection       sdl.Color
	imeText         sdl.Color
	button          sdl.Color
	buttonHover     sdl.Color
	buttonPressed   sdl.Color
	buttonChecked   sdl.Color
	buttonBorder    sdl.Color
	buttonHighlight sdl.Color
	menu            sdl.Color
	menuBorder      sdl.Color
	menuHover       sdl.Color
	menuSeparator   sdl.Color
	status          sdl.Color
	statusBorder    sdl.Color
	scrollbar       sdl.Color
}

var lightPalette = qThemePalette{
	window:          sdl.Color{R: 240, G: 240, B: 240, A: 255},
	surface:         sdl.Color{R: 255, G: 255, B: 255, A: 255},
	disabledSurface: sdl.Color{R: 240, G: 240, B: 240, A: 255},
	text:            sdl.Color{R: 30, G: 30, B: 30, A: 255},
	disabledText:    sdl.Color{R: 140, G: 140, B: 140, A: 255},
	placeholder:     sdl.Color{R: 150, G: 150, B: 150, A: 255},
	border:          sdl.Color{R: 173, G: 173, B: 173, A: 255},
	hoverBorder:     sdl.Color{R: 100, G: 100, B: 100, A: 255},
	accent:          sdl.Color{R: 0, G: 120, B: 215, A: 255},
	selection:       sdl.Color{R: 0, G: 120, B: 215, A: 70},
	imeText:         sdl.Color{R: 0, G: 90, B: 180, A: 255},
	button:          sdl.Color{R: 245, G: 245, B: 245, A: 255},
	buttonHover:     sdl.Color{R: 232, G: 241, B: 250, A: 255},
	buttonPressed:   sdl.Color{R: 205, G: 218, B: 232, A: 255},
	buttonChecked:   sdl.Color{R: 194, G: 219, B: 246, A: 255},
	buttonBorder:    sdl.Color{R: 173, G: 173, B: 173, A: 255},
	buttonHighlight: sdl.Color{R: 255, G: 255, B: 255, A: 180},
	menu:            sdl.Color{R: 250, G: 250, B: 250, A: 255},
	menuBorder:      sdl.Color{R: 145, G: 145, B: 145, A: 255},
	menuHover:       sdl.Color{R: 220, G: 235, B: 250, A: 255},
	menuSeparator:   sdl.Color{R: 205, G: 205, B: 205, A: 255},
	status:          sdl.Color{R: 245, G: 245, B: 245, A: 255},
	statusBorder:    sdl.Color{R: 190, G: 190, B: 190, A: 255},
	scrollbar:       sdl.Color{R: 190, G: 190, B: 190, A: 200},
}

var darkPalette = qThemePalette{
	window:          sdl.Color{R: 32, G: 33, B: 36, A: 255},
	surface:         sdl.Color{R: 43, G: 45, B: 49, A: 255},
	disabledSurface: sdl.Color{R: 37, G: 39, B: 42, A: 255},
	text:            sdl.Color{R: 232, G: 234, B: 237, A: 255},
	disabledText:    sdl.Color{R: 132, G: 136, B: 142, A: 255},
	placeholder:     sdl.Color{R: 160, G: 165, B: 172, A: 255},
	border:          sdl.Color{R: 82, G: 86, B: 92, A: 255},
	hoverBorder:     sdl.Color{R: 138, G: 180, B: 248, A: 255},
	accent:          sdl.Color{R: 138, G: 180, B: 248, A: 255},
	selection:       sdl.Color{R: 75, G: 125, B: 190, A: 110},
	imeText:         sdl.Color{R: 160, G: 198, B: 255, A: 255},
	button:          sdl.Color{R: 52, G: 55, B: 60, A: 255},
	buttonHover:     sdl.Color{R: 65, G: 70, B: 77, A: 255},
	buttonPressed:   sdl.Color{R: 48, G: 65, B: 84, A: 255},
	buttonChecked:   sdl.Color{R: 54, G: 79, B: 105, A: 255},
	buttonBorder:    sdl.Color{R: 91, G: 97, B: 106, A: 255},
	buttonHighlight: sdl.Color{R: 255, G: 255, B: 255, A: 24},
	menu:            sdl.Color{R: 43, G: 45, B: 49, A: 255},
	menuBorder:      sdl.Color{R: 85, G: 90, B: 98, A: 255},
	menuHover:       sdl.Color{R: 57, G: 68, B: 82, A: 255},
	menuSeparator:   sdl.Color{R: 78, G: 83, B: 91, A: 255},
	status:          sdl.Color{R: 39, G: 41, B: 45, A: 255},
	statusBorder:    sdl.Color{R: 76, G: 81, B: 89, A: 255},
	scrollbar:       sdl.Color{R: 96, G: 102, B: 111, A: 220},
}

func currentPalette() qThemePalette {
	if app := QApp(); app != nil && app.darkMode {
		return darkPalette
	}
	return lightPalette
}

// contrastTextColor は背景色 bg に対して最も読みやすい文字色（黒または白）を自動判定して返します。
func contrastTextColor(bg sdl.Color) sdl.Color {
	// 相対輝度の簡易計算（ITU-R BT.601）
	lum := 0.299*float64(bg.R) + 0.587*float64(bg.G) + 0.114*float64(bg.B)
	if lum > 150 {
		return sdl.Color{R: 24, G: 28, B: 34, A: 255} // 明るい背景には濃い黒文字
	}
	return sdl.Color{R: 255, G: 255, B: 255, A: 255} // 暗い背景には白文字
}

// selectionTextColor は palette.accent 背景の上で最も読みやすい反転文字色を返します。
func selectionTextColor() sdl.Color {
	return contrastTextColor(currentPalette().accent)
}
