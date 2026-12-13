package mobilert

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/elaous/xango"
	"github.com/elaous/xango/mobilegen"
)

type counter struct {
	count int
	name  string
	on    bool
}

func (c *counter) view() xango.Node {
	return xango.El("div", []xango.Attr{xango.A("class", "card")},
		xango.El("h1", nil, xango.Text("Count "), xango.Text(strconv.Itoa(c.count))),
		xango.El("input", []xango.Attr{xango.A("id", "name"), xango.A("value", c.name), xango.On("input", func(e xango.Event) { c.name = xango.EventValue[string](e) })}),
		xango.El("input", []xango.Attr{xango.A("id", "on"), xango.A("type", "checkbox"), xango.On("change", func(e xango.Event) { c.on = e.Checked })}),
		xango.El("button", []xango.Attr{xango.A("id", "inc"), xango.On("click", func(xango.Event) { c.count++ })}, xango.Text("+")),
	)
}

var styles = map[string]mobilegen.Style{"card": {Padding: 8}}

type tree struct {
	Rev  int `json:"rev"`
	Root struct {
		Kind     string `json:"kind"`
		Children []struct {
			Kind  string `json:"kind"`
			Text  string `json:"text"`
			Value string `json:"value"`
			ID    string `json:"id"`
		} `json:"children"`
		Style struct {
			Padding int `json:"padding"`
		} `json:"style"`
	} `json:"root"`
}

func parse(t *testing.T, s string) tree {
	t.Helper()
	var tr tree
	if err := json.Unmarshal([]byte(s), &tr); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, s)
	}
	return tr
}

func TestInitialTree(t *testing.T) {
	c := &counter{name: "Ana"}
	s, err := New(c.view, mobilegen.Options{Styles: styles})
	if err != nil {
		t.Fatal(err)
	}
	tr := parse(t, s.Tree())
	if tr.Rev != 1 || tr.Root.Kind != "column" || tr.Root.Style.Padding != 8 {
		t.Fatalf("tree = %+v", tr)
	}
	if tr.Root.Children[0].Text != "Count 0" || tr.Root.Children[1].Value != "Ana" || tr.Root.Children[1].ID != "name" {
		t.Fatalf("children = %+v", tr.Root.Children)
	}
}

func TestDispatchRunsHandlerAndRerenders(t *testing.T) {
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	out, err := s.Dispatch("inc", "click", "")
	if err != nil {
		t.Fatal(err)
	}
	tr := parse(t, out)
	if c.count != 1 || tr.Rev != 2 || tr.Root.Children[0].Text != "Count 1" {
		t.Fatalf("count %d tree %+v", c.count, tr)
	}
	if s.Tree() != out {
		t.Fatal("Tree must return the latest tree")
	}
}

func TestInputAndCheckboxEvents(t *testing.T) {
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	out, err := s.Dispatch("name", "input", "Zé")
	if err != nil {
		t.Fatal(err)
	}
	if c.name != "Zé" || parse(t, out).Root.Children[1].Value != "Zé" {
		t.Fatalf("name %q\n%s", c.name, out)
	}
	if _, err := s.Dispatch("on", "change", "true"); err != nil || !c.on {
		t.Fatalf("checkbox true: on=%v err=%v", c.on, err)
	}
	if _, err := s.Dispatch("on", "change", "false"); err != nil || c.on {
		t.Fatalf("checkbox false: on=%v err=%v", c.on, err)
	}
}

func TestBadDispatchKeepsTreeAndReportsWhy(t *testing.T) {
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	before := s.Tree()
	for _, tc := range []struct{ id, event, want string }{
		{"ghost", "click", `no "click" handler for id "ghost"`},
		{"inc", "input", `no "input" handler for id "inc"`},
	} {
		out, err := s.Dispatch(tc.id, tc.event, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s/%s: err = %v, want %q", tc.id, tc.event, err, tc.want)
		}
		if out != before || s.Tree() != before {
			t.Errorf("%s/%s changed the tree", tc.id, tc.event)
		}
	}
}

func TestPanicsBecomeErrors(t *testing.T) {
	explode := false
	render := func() xango.Node {
		if explode {
			panic("render boom")
		}
		return xango.El("button", []xango.Attr{xango.A("id", "b"), xango.On("click", func(xango.Event) { explode = true })}, xango.Text("x"))
	}
	s, _ := New(render, mobilegen.Options{})
	before := s.Tree()
	out, err := s.Dispatch("b", "click", "")
	if err == nil || !strings.Contains(err.Error(), "render panicked") || out != before {
		t.Fatalf("err = %v, tree changed = %v", err, out != before)
	}

	hp := func() xango.Node {
		return xango.El("button", []xango.Attr{xango.A("id", "b"), xango.On("click", func(xango.Event) { panic("handler boom") })}, xango.Text("x"))
	}
	s, _ = New(hp, mobilegen.Options{})
	if _, err := s.Dispatch("b", "click", ""); err == nil || !strings.Contains(err.Error(), "handler panicked") {
		t.Fatalf("err = %v", err)
	}
}

func TestInvalidInputIsRejected(t *testing.T) {
	if _, err := New(nil, mobilegen.Options{}); err == nil {
		t.Error("nil render accepted")
	}
	if _, err := New(func() xango.Node { return xango.El("canvas", nil) }, mobilegen.Options{}); err == nil {
		t.Error("unsupported tag accepted")
	}
	if _, err := New(func() xango.Node { return xango.Text("x") }, mobilegen.Options{Styles: map[string]mobilegen.Style{"a": {Color: "red"}}}); err == nil {
		t.Error("bad style color accepted")
	}
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	if _, err := s.Dispatch("inc", "swipe", ""); err == nil || !strings.Contains(err.Error(), "no \"swipe\" handler") {
		t.Errorf("err = %v", err)
	}
}

func TestConcurrentDispatchIsSafe(t *testing.T) {
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _, _ = s.Dispatch("inc", "click", "") }()
		go func() { defer wg.Done(); _ = s.Tree() }()
	}
	wg.Wait()
	if tr := parse(t, s.Tree()); c.count != 50 || tr.Rev != 51 {
		t.Fatalf("count %d rev %d", c.count, tr.Rev)
	}
}

func TestEventPayloadFollowsElementKindNotValue(t *testing.T) {
	var got xango.Event
	render := func() xango.Node {
		return xango.El("div", nil,
			xango.El("input", []xango.Attr{xango.A("id", "t"), xango.On("change", func(e xango.Event) { got = e })}),
			xango.El("input", []xango.Attr{xango.A("id", "c"), xango.A("type", "checkbox"), xango.On("change", func(e xango.Event) { got = e })}),
		)
	}
	s, _ := New(render, mobilegen.Options{})
	if _, err := s.Dispatch("t", "change", "true"); err != nil {
		t.Fatal(err)
	}
	if xango.EventValue[string](got) != "true" || got.Checked {
		t.Fatalf("text field change with %q: value %v checked %v", "true", got.Value, got.Checked)
	}
	if _, err := s.Dispatch("c", "change", "true"); err != nil {
		t.Fatal(err)
	}
	if !xango.EventValue[bool](got) || !got.Checked {
		t.Fatalf("checkbox: value %v checked %v", got.Value, got.Checked)
	}
	for _, bad := range []string{"on", "1", "", "TRUE"} {
		if _, err := s.Dispatch("c", "change", bad); err == nil || !strings.Contains(err.Error(), "checkbox value") {
			t.Errorf("checkbox value %q: err = %v", bad, err)
		}
	}
}

func TestFailedRenderKeepsRevAndRecovers(t *testing.T) {
	broken := false
	count := 0
	render := func() xango.Node {
		if broken {
			return xango.El("canvas", nil)
		}
		return xango.El("button", []xango.Attr{xango.A("id", "b"), xango.On("click", func(xango.Event) { count++; broken = count == 1 })}, xango.Text("x"))
	}
	s, _ := New(render, mobilegen.Options{})
	before := parse(t, s.Tree()).Rev
	if _, err := s.Dispatch("b", "click", ""); err == nil {
		t.Fatal("render of an unsupported tag must fail")
	}
	if rev := parse(t, s.Tree()).Rev; rev != before {
		t.Fatalf("rev changed on error: %d to %d", before, rev)
	}
	broken = false
	out, err := s.Refresh()
	if err != nil {
		t.Fatalf("Refresh after fixing the state: %v", err)
	}
	if parse(t, out).Rev != before+1 {
		t.Fatalf("rev after Refresh = %d, want %d", parse(t, out).Rev, before+1)
	}
	if _, err := s.Dispatch("b", "click", ""); err != nil || count != 2 {
		t.Fatalf("dispatch after recovery: err=%v count=%d", err, count)
	}
}

func TestDispatchRevRejectsStaleEvents(t *testing.T) {
	c := &counter{}
	s, _ := New(c.view, mobilegen.Options{})
	if _, err := s.DispatchRev(1, "inc", "click", ""); err != nil {
		t.Fatalf("current revision: %v", err)
	}
	_, err := s.DispatchRev(1, "inc", "click", "")
	if err == nil || !strings.Contains(err.Error(), "stale tree") || c.count != 1 {
		t.Fatalf("stale event: err=%v count=%d", err, c.count)
	}
	if _, err := s.DispatchRev(2, "inc", "click", ""); err != nil || c.count != 2 {
		t.Fatalf("revision 2: err=%v count=%d", err, c.count)
	}
}

func TestDuplicateIDIntroducedByRerenderIsAnError(t *testing.T) {
	dup := false
	render := func() xango.Node {
		second := "b2"
		if dup {
			second = "b1"
		}
		return xango.El("div", nil,
			xango.El("button", []xango.Attr{xango.A("id", "b1"), xango.On("click", func(xango.Event) { dup = true })}, xango.Text("a")),
			xango.El("button", []xango.Attr{xango.A("id", second), xango.On("click", func(xango.Event) {})}, xango.Text("b")),
		)
	}
	s, _ := New(render, mobilegen.Options{})
	before := s.Tree()
	if _, err := s.Dispatch("b1", "click", ""); err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("err = %v", err)
	}
	if s.Tree() != before {
		t.Fatal("tree must stay on the last good render")
	}
}

func TestHandlersFollowTheLatestRender(t *testing.T) {
	var calls []string
	round := "first"
	render := func() xango.Node {
		label := round
		return xango.El("button", []xango.Attr{xango.A("id", "b"), xango.On("click", func(xango.Event) { calls = append(calls, label); round = "second" })}, xango.Text(label))
	}
	s, _ := New(render, mobilegen.Options{})
	_, _ = s.Dispatch("b", "click", "")
	_, _ = s.Dispatch("b", "click", "")
	if strings.Join(calls, ",") != "first,second" {
		t.Fatalf("calls = %v", calls)
	}
}
