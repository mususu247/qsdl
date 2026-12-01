package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QSizePolicy は Qt の QSizePolicy::Policy に相当するサイズ伸縮ポリシーです
type QSizePolicy int

const (
	QSizePolicyFixed     QSizePolicy = iota // 指定された固定サイズを維持する
	QSizePolicyExpanding                    // 余白を埋めるように可能な限り伸縮する
)

// QSpacerItem は Qt の QSpacerItem（レイアウト内の空白・伸縮スペース）を再現します
type QSpacerItem struct {
	QBaseWidget
	width   float32
	height  float32
	hPolicy QSizePolicy
	vPolicy QSizePolicy
}

// NewQSpacerItem は幅・高さ・水平/垂直ポリシーを指定して QSpacerItem を生成します
func NewQSpacerItem(w, h float32, hPolicy, vPolicy QSizePolicy) *QSpacerItem {
	return &QSpacerItem{
		width:   w,
		height:  h,
		hPolicy: hPolicy,
		vPolicy: vPolicy,
	}
}

// ChangeSize はスペーサーのサイズとポリシーを後から変更します（Qtの changeSize に相当）
func (s *QSpacerItem) ChangeSize(w, h float32, hPolicy, vPolicy QSizePolicy) {
	s.width = w
	s.height = h
	s.hPolicy = hPolicy
	s.vPolicy = vPolicy
}

// Draw はスペーサーが透明な空白であるため何も描画しません
func (s *QSpacerItem) Draw(renderer *sdl.Renderer) {
	s.QBaseWidget.Draw(renderer)
}

// HandleEvent はイベントを消費せずスルーします
func (s *QSpacerItem) HandleEvent(event *sdl.Event) bool {
	return false
}
