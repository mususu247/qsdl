package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

type QSizePolicy int

const (
	QSizePolicyFixed QSizePolicy = iota
	QSizePolicyExpanding
)

type QSpacerItem struct {
	QBaseWidget
	width   float32
	height  float32
	hPolicy QSizePolicy
	vPolicy QSizePolicy
}

type QWidgetSizePolicy struct {
	Horizontal QSizePolicy
	Vertical   QSizePolicy
}

const (
	QSizePolicyPreferred QSizePolicy = iota + 2
	QSizePolicyMinimum
	QSizePolicyMaximum
)

func NewQSizePolicy(horizontal, vertical QSizePolicy) QWidgetSizePolicy {
	return QWidgetSizePolicy{
		Horizontal: horizontal,
		Vertical:   vertical,
	}
}

func NewQSpacerItem(w, h float32, hPolicy, vPolicy QSizePolicy) *QSpacerItem {
	return &QSpacerItem{
		width:   w,
		height:  h,
		hPolicy: hPolicy,
		vPolicy: vPolicy,
	}
}

func (s *QSpacerItem) ChangeSize(w, h float32, hPolicy, vPolicy QSizePolicy) {
	s.width = w
	s.height = h
	s.hPolicy = hPolicy
	s.vPolicy = vPolicy
}

func (s *QSpacerItem) Draw(renderer *sdl.Renderer) {
	s.QBaseWidget.Draw(renderer)
}

func (s *QSpacerItem) HandleEvent(event *sdl.Event) bool {
	return false
}
