// Package hellomobile is the demo component and its gomobile-bindable app.
package hellomobile

import (
	"github.com/elaous/xango"
	"github.com/elaous/xango/mobilegen"
	"github.com/elaous/xango/mobilert"
)

var Styles = map[string]mobilegen.Style{
	"card":    {Padding: 16, Radius: 12, Background: "#F3F4F6"},
	"muted":   {Color: "#6B7280", FontSize: 14},
	"primary": {Padding: 8, Radius: 8, Background: "#1A56DB", Color: "#FFFFFF", Bold: true},
}

type state struct {
	name      string
	greetings int
}

func (s *state) view() xango.Node {
	return Hello(HelloProps{
		Name:      s.name,
		Greetings: s.greetings,
		OnName:    func(e xango.Event) { s.name = xango.EventValue[string](e) },
		OnGreet:   func(xango.Event) { s.greetings++ },
	})
}

// App runs the demo component for a native shell.
type App struct {
	session *mobilert.Session
}

func NewApp() (*App, error) {
	s := &state{name: "xango"}
	session, err := mobilert.New(s.view, mobilegen.Options{Styles: Styles})
	if err != nil {
		return nil, err
	}
	return &App{session: session}, nil
}

// Tree returns the current tree as JSON.
func (a *App) Tree() string { return a.session.Tree() }

// Dispatch delivers an event produced by the tree with revision rev. On error
// call Tree for the current tree.
func (a *App) Dispatch(rev int, id, event, value string) (string, error) {
	return a.session.DispatchRev(rev, id, event, value)
}

// Refresh renders again without an event.
func (a *App) Refresh() (string, error) { return a.session.Refresh() }
