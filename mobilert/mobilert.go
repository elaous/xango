// Package mobilert runs a xango component for a native shell. Go owns the
// state: Session renders the component to JSON, accepts events by id, runs the
// component's handler, renders again and returns the new tree.
//
// A native interpreter draws the JSON (see mobilegen.JSON for the schema) and
// sends user input back through Dispatch. Session.Tree, Dispatch, DispatchRev
// and Refresh use only strings and ints and can be bound with gomobile; New
// takes a Go function, so each app MUST wrap it in its own bindable
// constructor. gomobile drops the returned tree when Dispatch returns an
// error, so natives MUST call Tree after an error.
//
// Handlers and the render function run while the session is locked. They MUST
// only change state and MUST NOT call Tree, Dispatch, DispatchRev or Refresh.
// The session does not protect the component's own state: work that finishes
// later (a timer, a network reply) MUST synchronise with the component and then
// call Refresh. Ids MUST be stable between renders for the same element;
// DispatchRev rejects events sent for an older tree.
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
	kinds    map[mobilegen.Binding]string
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
// event is "click", "input" or "change". value is the text for a text field
// and "true" or "false" for a checkbox; it is ignored for a button. On error
// the previous tree stays current.
func (s *Session) Dispatch(id, event, value string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dispatch(id, event, value)
}

// DispatchRev is Dispatch for an event produced by the tree with revision rev;
// it fails with a stale-tree error when a newer tree has been rendered since.
func (s *Session) DispatchRev(rev int, id, event, value string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rev != s.rev {
		return s.tree, fmt.Errorf("mobilert: stale tree: event is for revision %d, current is %d", rev, s.rev)
	}
	return s.dispatch(id, event, value)
}

// Refresh renders again without an event, for example after async work or a
// failed render.
func (s *Session) Refresh() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refresh(); err != nil {
		return s.tree, err
	}
	return s.tree, nil
}

func (s *Session) dispatch(id, event, value string) (string, error) {
	binding := mobilegen.Binding{ID: id, Event: event}
	handler, ok := s.handlers[binding]
	if !ok {
		return s.tree, fmt.Errorf("mobilert: no %q handler for id %q", event, id)
	}
	ev, err := newEvent(s.kinds[binding], event, value)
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

func newEvent(kind, event, value string) (xango.Event, error) {
	switch kind {
	case "checkbox":
		checked, err := strconv.ParseBool(value)
		if err != nil || (value != "true" && value != "false") {
			return xango.Event{}, fmt.Errorf("mobilert: checkbox value must be \"true\" or \"false\", got %q", value)
		}
		return xango.NewEvent(event, checked, checked, nil, nil), nil
	case "textfield":
		return xango.NewEvent(event, value, false, nil, nil), nil
	}
	return xango.NewEvent(event, nil, false, nil, nil), nil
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
	s.kinds = res.Kinds
	return nil
}
