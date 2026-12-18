package hellomobile

import (
	"encoding/json"
	"strings"
	"testing"
)

type tree struct {
	Rev int `json:"rev"`
}

func rev(t *testing.T, s string) int {
	t.Helper()
	var tr tree
	if err := json.Unmarshal([]byte(s), &tr); err != nil {
		t.Fatalf("invalid tree: %v\n%s", err, s)
	}
	return tr.Rev
}

func TestNativeClientFlow(t *testing.T) {
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	tr := app.Tree()
	for _, want := range []string{`"text":"Hello, xango!"`, `"text":"Greeted 0 times."`, `"id":"name"`, `"id":"greet"`} {
		if !strings.Contains(tr, want) {
			t.Fatalf("initial tree lacks %s\n%s", want, tr)
		}
	}

	out, err := app.Dispatch(rev(t, tr), "greet", "click", "")
	if err != nil || !strings.Contains(out, `"text":"Greeted 1 times."`) {
		t.Fatalf("greet: err=%v\n%s", err, out)
	}
	out, err = app.Dispatch(rev(t, out), "name", "input", "Ana")
	if err != nil || !strings.Contains(out, `"text":"Hello, Ana!"`) || !strings.Contains(out, `"value":"Ana"`) {
		t.Fatalf("rename: err=%v\n%s", err, out)
	}
}

func TestStaleEventIsRejectedAndTreeStaysReadable(t *testing.T) {
	app, _ := NewApp()
	first := rev(t, app.Tree())
	if _, err := app.Dispatch(first, "greet", "click", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Dispatch(first, "greet", "click", ""); err == nil || !strings.Contains(err.Error(), "stale tree") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(app.Tree(), `"text":"Greeted 1 times."`) {
		t.Fatal("a rejected event must not change state")
	}
}

func TestRefreshAdvancesRevision(t *testing.T) {
	app, _ := NewApp()
	before := rev(t, app.Tree())
	out, err := app.Refresh()
	if err != nil || rev(t, out) != before+1 {
		t.Fatalf("err=%v rev=%d, want %d", err, rev(t, out), before+1)
	}
}

type fakeBattery struct {
	level    int
	charging bool
}

func (f *fakeBattery) Level() int     { return f.level }
func (f *fakeBattery) Charging() bool { return f.charging }

func TestBatteryIsShownAndUpdated(t *testing.T) {
	fake := &fakeBattery{level: 80}
	app, err := NewAppWithBattery(fake)
	if err != nil {
		t.Fatal(err)
	}
	if tr := app.Tree(); !strings.Contains(tr, `"text":"Battery: 80%"`) {
		t.Fatalf("initial tree lacks battery\n%s", tr)
	}
	fake.level, fake.charging = 79, true
	out, err := app.OnBattery()
	if err != nil || !strings.Contains(out, `"text":"Battery: 79% (charging)"`) {
		t.Fatalf("err=%v\n%s", err, out)
	}
}

func TestBatteryUnknownAndMissing(t *testing.T) {
	app, _ := NewApp()
	if tr := app.Tree(); !strings.Contains(tr, `"text":"Battery: unavailable"`) {
		t.Fatalf("no battery\n%s", tr)
	}
	app, _ = NewAppWithBattery(&fakeBattery{level: -1})
	if tr := app.Tree(); !strings.Contains(tr, `"text":"Battery: unknown"`) {
		t.Fatalf("unknown level\n%s", tr)
	}
}
