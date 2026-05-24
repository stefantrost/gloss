package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up           key.Binding
	Down         key.Binding
	PageUp       key.Binding
	PageDown     key.Binding
	Top          key.Binding
	Bottom       key.Binding
	Visual       key.Binding
	Annotate     key.Binding
	Save         key.Binding
	Quit         key.Binding
	ForceQuit    key.Binding
	SaveQuit     key.Binding
	NextAnnot    key.Binding
	PrevAnnot    key.Binding
	Help         key.Binding
	Confirm      key.Binding
	Cancel       key.Binding
	InsertBefore key.Binding
	InsertAfter  key.Binding
	OpenBelow    key.Binding
	OpenAbove    key.Binding
	DeleteChar   key.Binding
	DeleteLine   key.Binding
	ChangeLine   key.Binding
}

var keys = keyMap{
	Up:           key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
	Down:         key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
	PageUp:       key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "page up")),
	PageDown:     key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "page down")),
	Top:          key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
	Bottom:       key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),
	Visual:       key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "visual select")),
	Annotate:     key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "annotate")),
	Save:         key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "save")),
	Quit:         key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
	ForceQuit:    key.NewBinding(key.WithKeys("Q"), key.WithHelp("Q", "force quit")),
	SaveQuit:     key.NewBinding(key.WithKeys("Z"), key.WithHelp("ZZ", "save & quit")),
	NextAnnot:    key.NewBinding(key.WithKeys("]"), key.WithHelp("]a", "next annotation")),
	PrevAnnot:    key.NewBinding(key.WithKeys("["), key.WithHelp("[a", "prev annotation")),
	Help:         key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	Confirm:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "confirm")),
	Cancel:       key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	InsertBefore: key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "insert at start")),
	InsertAfter:  key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "insert at end")),
	OpenBelow:    key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open line below")),
	OpenAbove:    key.NewBinding(key.WithKeys("O"), key.WithHelp("O", "open line above")),
	DeleteChar:   key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "delete char")),
	DeleteLine:   key.NewBinding(key.WithKeys("d"), key.WithHelp("dd", "delete line")),
	ChangeLine:   key.NewBinding(key.WithKeys("c"), key.WithHelp("cc", "change line")),
}
