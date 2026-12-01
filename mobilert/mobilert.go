// Package mobilert runs a xango component for a native shell. Go owns the
// state: Session renders the component to JSON, accepts events by id, runs the
// component's handler, renders again and returns the new tree.
//
// The API uses only strings, so it can be bound with gomobile. A native
// interpreter draws the JSON and sends user input back through Dispatch.
// Handlers MUST only change state: they run while the session is locked, so
// calling Dispatch from a handler deadlocks.
package mobilert

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"github.com/elaous/xango"
	"github.com/elaous/xango/mobilegen"
)

type Session struct {
	mu       sync.Mutex
	render   func() xango.Node
	opts     mobilegen.Options
	handlers map[mobilegen.Binding]xango.EventHandler
	rev      int
	tree     string
}

type envelope struct {
	Rev  int             `json:"rev"`
	Root json.RawMessage `json:"root"`
}

// New renders the component once. Options.Styles maps classes to native styles.
func New(render func() xango.Node, opts mobilegen.Options) (*Session, error) {
	if render == nil {
		return nil, fmt.Errorf("mobilert: render function is required")
	}
	s := &Session{render: render, opts: opts}
	if err := s.refresh(); err != nil {
		return nil, err
	}
	return s, nil
}

// Tree returns the current tree as {"rev":N,"root":{...}}.
func (s *Session) Tree() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tree
}

// Dispatch delivers a native event, then returns the tree after re-rendering.
// event is "click", "input" or "change"; value is the text for input and
// "true" or "false" for a checkbox change.
func (s *Session) Dispatch(id, event, value string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	handler, ok := s.handlers[mobilegen.Binding{ID: id, Event: event}]
	if !ok {
		return s.tree, fmt.Errorf("mobilert: no %q handler for id %q", event, id)
	}
	ev, err := newEvent(event, value)
	if err != nil {
		return s.tree, err
	}
	if err := callHandler(handler, ev); err != nil {
		return s.tree, err
	}
	if err := s.refresh(); err != nil {
		return s.tree, err
	}
	return s.tree, nil
}

func newEvent(event, value string) (xango.Event, error) {
	switch event {
	case "click":
		return xango.NewEvent("click", nil, false, nil, nil), nil
	case "input", "change":
		if event == "change" && (value == "true" || value == "false") {
			checked, _ := strconv.ParseBool(value)
			return xango.NewEvent("change", checked, checked, nil, nil), nil
		}
		return xango.NewEvent(event, value, false, nil, nil), nil
	}
	return xango.Event{}, fmt.Errorf("mobilert: unsupported event %q", event)
}

func callHandler(h xango.EventHandler, ev xango.Event) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mobilert: handler panicked: %v", r)
		}
	}()
	h(ev)
	return nil
}

func (s *Session) refresh() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mobilert: render panicked: %v", r)
		}
	}()
	res, err := mobilegen.JSON(s.render(), s.opts)
	if err != nil {
		return err
	}
	data, err := json.Marshal(envelope{Rev: s.rev + 1, Root: json.RawMessage(res.Source)})
	if err != nil {
		return err
	}
	s.rev++
	s.tree = string(data)
	s.handlers = res.Handlers
	return nil
}
