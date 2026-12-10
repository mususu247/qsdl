package qsdl

import (
	"github.com/Zyko0/go-sdl3/sdl"
)

// QStackedWidget は複数のウィジェットを1つずつ切り替えて表示するコンテナです（タブバーなし）。
type QStackedWidget struct {
	QBaseWidget
	pages        []QWidget
	currentIndex int

	CurrentChanged QSignal[int]
	WidgetRemoved  QSignal[int]
}

func NewQStackedWidget() *QStackedWidget {
	return &QStackedWidget{
		currentIndex: -1,
	}
}

// AddWidget は末尾にページを追加し、そのインデックスを返します。
func (s *QStackedWidget) AddWidget(w QWidget) int {
	return s.InsertWidget(len(s.pages), w)
}

// InsertWidget は指定した位置にページを挿入し、そのインデックスを返します。
func (s *QStackedWidget) InsertWidget(index int, w QWidget) int {
	if w == nil {
		return -1
	}
	if index < 0 {
		index = 0
	}
	if index > len(s.pages) {
		index = len(s.pages)
	}

	s.pages = append(s.pages, nil)
	copy(s.pages[index+1:], s.pages[index:])
	s.pages[index] = w
	s.AddChild(w)

	if s.currentIndex < 0 {
		s.currentIndex = index
		s.updatePageBounds()
		s.CurrentChanged.Emit(s.currentIndex)
	} else if index <= s.currentIndex {
		s.currentIndex++
		s.updatePageBounds()
	} else {
		s.updatePageBounds()
	}
	return index
}

// RemoveWidget は指定したウィジェットをスタックから削除します。
func (s *QStackedWidget) RemoveWidget(w QWidget) {
	idx := s.IndexOf(w)
	if idx < 0 {
		return
	}
	s.pages = append(s.pages[:idx], s.pages[idx+1:]...)

	for i, child := range s.children {
		if child == w {
			s.children = append(s.children[:i], s.children[i+1:]...)
			break
		}
	}

	s.WidgetRemoved.Emit(idx)

	if len(s.pages) == 0 {
		s.currentIndex = -1
		s.CurrentChanged.Emit(-1)
		return
	}

	if idx < s.currentIndex {
		s.currentIndex--
	} else if idx == s.currentIndex {
		if s.currentIndex >= len(s.pages) {
			s.currentIndex = len(s.pages) - 1
		}
		s.updatePageBounds()
		s.CurrentChanged.Emit(s.currentIndex)
		return
	}
	s.updatePageBounds()
}

func (s *QStackedWidget) Count() int        { return len(s.pages) }
func (s *QStackedWidget) CurrentIndex() int { return s.currentIndex }

func (s *QStackedWidget) Widget(index int) QWidget {
	if index < 0 || index >= len(s.pages) {
		return nil
	}
	return s.pages[index]
}

func (s *QStackedWidget) IndexOf(w QWidget) int {
	for i, page := range s.pages {
		if page == w {
			return i
		}
	}
	return -1
}

func (s *QStackedWidget) CurrentWidget() QWidget {
	return s.Widget(s.currentIndex)
}

func (s *QStackedWidget) SetCurrentIndex(index int) {
	if index < 0 || index >= len(s.pages) || s.currentIndex == index {
		return
	}
	s.currentIndex = index
	s.updatePageBounds()
	s.CurrentChanged.Emit(index)
}

func (s *QStackedWidget) SetCurrentWidget(w QWidget) {
	if idx := s.IndexOf(w); idx >= 0 {
		s.SetCurrentIndex(idx)
	}
}

func (s *QStackedWidget) SetBounds(bounds QRect) {
	s.QBaseWidget.SetBounds(bounds)
	s.updatePageBounds()
}

func (s *QStackedWidget) Children() []QWidget {
	if cur := s.CurrentWidget(); cur != nil {
		return []QWidget{cur}
	}
	return nil
}

func (s *QStackedWidget) updatePageBounds() {
	bounds := s.GetBounds()
	for _, page := range s.pages {
		if page != nil {
			page.SetBounds(bounds)
		}
	}
}

func (s *QStackedWidget) HandleEvent(event *sdl.Event) bool {
	if cur := s.CurrentWidget(); cur != nil {
		return cur.HandleEvent(event)
	}
	return false
}

func (s *QStackedWidget) Draw(renderer *sdl.Renderer) {
	bounds := s.GetBounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}

	if s.hasBackgroundColor {
		bg := s.backgroundColor
		renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A)
		renderer.RenderFillRect(&sdl.FRect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H})
	}

	if cur := s.CurrentWidget(); cur != nil {
		cur.Draw(renderer)
	}
}
