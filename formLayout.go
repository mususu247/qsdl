package qsdl

// QFormLayout はラベルと入力ウィジェットを行単位で配置します。
type QFormLayout struct {
	*QGridLayout
	row int
}

func NewQFormLayout() *QFormLayout {
	grid := NewQGridLayout()
	grid.SetColumnStretch(0, 1)
	grid.SetColumnStretch(1, 3)
	return &QFormLayout{QGridLayout: grid}
}

func (l *QFormLayout) AddRow(label string, field QWidget) {
	if field == nil {
		panic("field widget must not be nil")
	}
	l.AddRowWithLabel(NewQLabel(label), field)
}

// AddRowWithLabel は任意のウィジェットをラベルとして行に追加します。
func (l *QFormLayout) AddRowWithLabel(label, field QWidget) {
	if label == nil || field == nil {
		panic("label and field widgets must not be nil")
	}
	l.QGridLayout.AddWidget(label, l.row, 0)
	l.QGridLayout.AddWidget(field, l.row, 1)
	l.row++
}
