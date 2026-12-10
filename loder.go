package qsdl

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/mususu247/elements"
)

type QUiLoader struct {
	doc     elements.Dom
	widgets map[int64]any
}

func (ld *QUiLoader) GetProperty(node *elements.Node) map[string]any {
	var result map[string]any
	result = make(map[string]any)

	propertys := node.GetChildsByTagName("property")
	for i := range propertys {
		property := propertys[i]
		name := propertys[i].GetAttribute("name")

		child := property.FirstChild()
		switch child.Name() {
		case "string":
			v := child.TextContent()
			result[name] = v
		case "bool":
			v := child.TextContent()
			switch v {
			case "true":
				result[name] = true
			default:
				result[name] = false
			}
		case "rect":
			v := []int32{0, 0, 0, 0}
			ref := []string{"x", "y", "width", "height"}
			for j := range ref {
				grand := child.GetFirstByTagName(ref[j])
				text := grand.TextContent()
				value, err := strconv.ParseInt(text, 10, 64)
				if err == nil {
					v[j] = int32(value)
				}
			}
			result[name] = v
		}
	}
	return result
}

func (ld *QUiLoader) Action(node *elements.Node) int64 {
	if node.Name() != "action" {
		return -1
	}

	var text string
	property := ld.GetProperty(node)
	for k := range property {
		switch k {
		case "text":
			v := property[k]
			switch x := v.(type) {
			case string:
				text = x
			}
		}
	}

	num := node.Num()
	w := NewQAction(text)
	ld.widgets[num] = w
	return num
}

func (ld *QUiLoader) FindAction(find string) *QAction {
	root := ld.doc.Root()
	actions := root.GetElementsByTagName("action")
	for i := range actions {
		name := actions[i].GetAttribute("name")

		if name == find {
			num := actions[i].Num()
			v := ld.widgets[num]
			switch x := v.(type) {
			case *QAction:
				return x
			}
		}
	}
	return nil
}

func (ld *QUiLoader) Window(node *elements.Node) int64 {
	var title string
	var rect []int32

	property := ld.GetProperty(node)
	for k := range property {
		switch k {
		case "windowTitle":
			v := property[k]
			switch x := v.(type) {
			case string:
				title = x
			}
		case "geometry":
			v := property[k]
			switch x := v.(type) {
			case []int32:
				rect = x
			}
		}
	}

	num := node.Num()
	w := NewQWindow(title, rect[2], rect[3])
	ld.widgets[num] = w

	actions := node.GetChildsByTagName("action")
	for i := range actions {
		ld.Action(actions[i])
	}

	widgets := node.GetChildsByTagName("widget")
	for i := range widgets {
		ld.AddWidget(node, widgets[i])
	}

	return num
}

func (ld *QUiLoader) StatusBar(parent, node *elements.Node) int64 {
	num := node.Num()
	w := NewQStatusBar()
	ld.widgets[num] = w

	if parent != nil {
		n := parent.Num()
		v := ld.widgets[n]
		switch x := v.(type) {
		case *QWindow:
			x.SetStatusBar(w)
		}
	}
	return num
}

func (ld *QUiLoader) Menu(parent, node *elements.Node) int64 {
	num := node.Num()

	var title string
	property := ld.GetProperty(node)
	for k := range property {
		switch k {
		case "title":
			v := property[k]
			switch x := v.(type) {
			case string:
				title = x
			}
		}
	}

	w := NewQMenu(title)
	ld.widgets[num] = w

	actions := node.GetChildsByTagName("addaction")
	for i := range actions {
		name := actions[i].GetAttribute("name")

		if name == "separator" {
			w.AddSeparator()
		} else {
			act := ld.FindAction(name)
			if act != nil {
				w.AddActionObject(act)
			}
		}
	}

	widgets := node.GetChildsByTagName("widget")
	for i := range widgets {
		ld.AddWidget(node, widgets[i])
	}

	if parent != nil {
		n := parent.Num()
		v := ld.widgets[n]
		switch x := v.(type) {
		case *QMenuBar:
			x.AddMenuObject(w)
		case *QMenu:
			x.AddMenuObject(w)
		}
	}
	return num
}

func (ld *QUiLoader) MenuBar(parent, node *elements.Node) int64 {
	num := node.Num()
	w := NewQMenuBar()
	ld.widgets[num] = w

	widgets := node.GetChildsByTagName("widget")
	for i := range widgets {
		ld.AddWidget(node, widgets[i])
	}

	if parent != nil {
		n := parent.Num()
		v := ld.widgets[n]
		switch x := v.(type) {
		case *QWindow:
			x.SetMenuBar(w)
		}
	}
	return num
}

func (ld *QUiLoader) Widget(parent, node *elements.Node) int64 {
	num := node.Num()
	return num
}

func (ld *QUiLoader) AddWidget(parent, node *elements.Node) int64 {
	class := node.GetAttribute("class")
	switch class {
	case "QMainWindow":
		return ld.Window(node)
	case "QStatusBar":
		return ld.StatusBar(parent, node)
	case "QMenuBar":
		return ld.MenuBar(parent, node)
	case "QMenu":
		return ld.Menu(parent, node)
	case "QWidget":
		return ld.Widget(parent, node)
	}
	return -1
}

func (ld *QUiLoader) Load(fileName string) *QWindow {
	_, err := os.Stat(fileName)
	if err != nil {
		return nil
	}

	fileName, _ = filepath.Abs(fileName)

	ld.doc.Init()
	root := ld.doc.Root()
	root.Import(fileName, ".xml")

	ld.widgets = make(map[int64]any)
	class := root.GetFirstByTagName("class")
	text := class.TextContent()
	if text != "MainWindow" {
		ld.doc.Close()
		return nil
	}

	widget := root.GetFirstByTagName("widget")
	num := ld.AddWidget(nil, widget)
	if v, ok := ld.widgets[num]; ok {
		switch x := v.(type) {
		case *QWindow:
			return x
		}
	}

	return nil
}

func (ld *QUiLoader) Close() error {
	for k := range ld.widgets {
		delete(ld.widgets, k)
	}
	return nil
}
