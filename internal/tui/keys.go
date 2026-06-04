package tui

import "charm.land/bubbles/v2/key"

type keyMap struct {
	Next    key.Binding
	Prev    key.Binding
	Enter   key.Binding
	Search  key.Binding
	NextPg  key.Binding
	PrevPg  key.Binding
	Open    key.Binding
	Back    key.Binding
	Help    key.Binding
	Quit    key.Binding
	ScrollDn key.Binding
	ScrollUp key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Next, k.Prev},
		{k.ScrollDn, k.ScrollUp},
		{k.Search, k.NextPg, k.PrevPg},
		{k.Enter, k.Open, k.Back},
		{k.Help, k.Quit},
	}
}

var keys = keyMap{
	Next: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j/↓", "next job"),
	),
	Prev: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k/↑", "prev job"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "open URL"),
	),
	Search: key.NewBinding(
		key.WithKeys("s", "/"),
		key.WithHelp("s", "search"),
	),
	NextPg: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "next page"),
	),
	PrevPg: key.NewBinding(
		key.WithKeys("p"),
		key.WithHelp("p", "prev page"),
	),
	Open: key.NewBinding(
		key.WithKeys("o"),
		key.WithHelp("o", "open URL"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	ScrollDn: key.NewBinding(
		key.WithKeys("l", "pgdown"),
		key.WithHelp("l/pgdn", "scroll detail"),
	),
	ScrollUp: key.NewBinding(
		key.WithKeys("h", "pgup"),
		key.WithHelp("h/pgup", "scroll detail"),
	),
}
