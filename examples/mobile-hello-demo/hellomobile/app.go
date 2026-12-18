// Package hellomobile is the demo component and its gomobile-bindable app.
package hellomobile

import (
	"sync"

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

	mu      sync.Mutex
	battery string
}

func (s *state) setBattery(b Battery) {
	text := describeBattery(b)
	s.mu.Lock()
	s.battery = text
	s.mu.Unlock()
}

func (s *state) batteryText() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.battery
}

func (s *state) view() xango.Node {
	return Hello(HelloProps{
		Name:      s.name,
		Greetings: s.greetings,
		Battery:   s.batteryText(),
		OnName:    func(e xango.Event) { s.name = xango.EventValue[string](e) },
		OnGreet:   func(xango.Event) { s.greetings++ },
	})
}

// App runs the demo component for a native shell.
type App struct {
	session *mobilert.Session
	state   *state
	battery Battery
}

// NewApp starts the app with no battery source.
func NewApp() (*App, error) { return NewAppWithBattery(nil) }

// NewAppWithBattery starts the app showing the battery read from b.
func NewAppWithBattery(b Battery) (*App, error) {
	s := &state{name: "xango"}
	s.setBattery(b)
	session, err := mobilert.New(s.view, mobilegen.Options{Styles: Styles})
	if err != nil {
		return nil, err
	}
	return &App{session: session, state: s, battery: b}, nil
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

// OnBattery re-reads the battery and renders again. Call it when the level or charging state changes.
func (a *App) OnBattery() (string, error) {
	a.state.setBattery(a.battery)
	return a.session.Refresh()
}
