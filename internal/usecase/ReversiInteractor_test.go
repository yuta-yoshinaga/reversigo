package usecase

import (
	"reflect"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

type fakeGame struct {
	canContinue bool
	setting     *domain.ReversiSetting
	calls       []string
	events      []domain.ReversiEvent
	plays       [][2]int
}

func (g *fakeGame) GetmSetting() *domain.ReversiSetting {
	g.calls = append(g.calls, "setting")
	return g.setting
}

func (g *fakeGame) Reset() { g.calls = append(g.calls, "reset") }

func (g *fakeGame) Continue(*domain.ReversiSetting) bool {
	g.calls = append(g.calls, "continue")
	return g.canContinue
}

func (g *fakeGame) Redraw() { g.calls = append(g.calls, "redraw") }

func (g *fakeGame) Undo() { g.calls = append(g.calls, "undo") }

func (g *fakeGame) Play(y, x int) {
	g.calls = append(g.calls, "play")
	g.plays = append(g.plays, [2]int{y, x})
}

func (g *fakeGame) TakeEvents() []domain.ReversiEvent {
	g.calls = append(g.calls, "take")
	e := g.events
	g.events = nil
	return e
}

type fakePresenter struct {
	calls  []string
	events [][]domain.ReversiEvent
}

func (p *fakePresenter) Output(events []domain.ReversiEvent) string {
	p.calls = append(p.calls, "output")
	p.events = append(p.events, events)
	return "ok"
}

func (p *fakePresenter) OutputUnknown() string {
	p.calls = append(p.calls, "unknown")
	return "unknown"
}
func TestInteractorOrderAndSettingCopy(t *testing.T) {
	g := &fakeGame{setting: domain.NewReversiSetting()}
	p := &fakePresenter{}
	i := NewReversiInteractor(g, p)
	settingEvents := []domain.ReversiEvent{{Kind: domain.CurColMsg, Text: "setting"}}
	g.events = settingEvents
	s := domain.NewReversiSetting()
	s.Mode = domain.DEF_MODE_TWO
	if response, err := i.SetSetting(s); err != nil || response != "ok" {
		t.Fatal("response")
	}
	if g.setting.Mode != domain.DEF_MODE_TWO {
		t.Fatal("setting not copied")
	}
	if !reflect.DeepEqual(p.events[0], settingEvents) {
		t.Fatalf("setting events got %v want %v", p.events[0], settingEvents)
	}
	want := []string{"setting", "reset", "take"}
	if !reflect.DeepEqual(g.calls, want) {
		t.Fatalf("calls %v want %v", g.calls, want)
	}
	playEvents := []domain.ReversiEvent{{Kind: domain.DrawSingle, Y: 2, X: 4}}
	g.events = playEvents
	i.Play(2, 4)
	if got, want := g.plays[0], [2]int{2, 4}; got != want {
		t.Fatalf("Play coordinates got y=%d x=%d want y=%d x=%d", got[0], got[1], want[0], want[1])
	}
	if !reflect.DeepEqual(p.events[1], playEvents) {
		t.Fatalf("play events got %v want %v", p.events[1], playEvents)
	}
	if !reflect.DeepEqual(g.calls, []string{"setting", "reset", "take", "play", "take"}) {
		t.Fatalf("play calls %v", g.calls)
	}
	if i.Unknown() != "unknown" {
		t.Fatal("unknown response")
	}
}

func TestInteractorInvalidSettingDoesNotTouchGame(t *testing.T) {
	g := &fakeGame{setting: domain.NewReversiSetting()}
	original := *g.setting
	p := &fakePresenter{}
	i := NewReversiInteractor(g, p)
	s := domain.NewReversiSetting()
	s.MasuCnt = 21
	for name, command := range map[string]func(*domain.ReversiSetting) (string, error){"SetSetting": i.SetSetting, "Resume": i.Resume} {
		response, err := command(s)
		if err == nil || response != "" {
			t.Fatalf("%s()=(%q,%v), want empty response and error", name, response, err)
		}
	}
	if len(g.calls) != 0 || *g.setting != original || len(p.calls) != 0 {
		t.Fatalf("invalid setting touched dependencies: game calls=%v presenter calls=%v", g.calls, p.calls)
	}
}

func TestInteractorResume(t *testing.T) {
	for _, tc := range []struct {
		canContinue bool
		want        []string
	}{{true, []string{"continue", "take"}}, {false, []string{"continue", "setting", "reset", "take"}}} {
		g := &fakeGame{setting: domain.NewReversiSetting(), canContinue: tc.canContinue}
		if got, err := NewReversiInteractor(g, &fakePresenter{}).Resume(domain.NewReversiSetting()); got != "ok" || err != nil {
			t.Fatalf("Resume() = (%q, %v), want ok", got, err)
		}
		if !reflect.DeepEqual(g.calls, tc.want) {
			t.Errorf("canContinue=%v: calls=%v, want %v", tc.canContinue, g.calls, tc.want)
		}
	}
}

func TestInteractorRedraw(t *testing.T) {
	events := []domain.ReversiEvent{{Kind: domain.DrawSingle, Y: 1, X: 2}}
	g := &fakeGame{setting: domain.NewReversiSetting(), events: events}
	p := &fakePresenter{}
	if got := NewReversiInteractor(g, p).Redraw(); got != "ok" {
		t.Fatalf("Redraw() = %q, want ok", got)
	}
	if !reflect.DeepEqual(g.calls, []string{"redraw", "take"}) || !reflect.DeepEqual(p.events[0], events) {
		t.Fatalf("calls=%v events=%v", g.calls, p.events)
	}
}

func TestInteractorUndo(t *testing.T) {
	events := []domain.ReversiEvent{{Kind: domain.Moves, Text: "1e3"}}
	g := &fakeGame{setting: domain.NewReversiSetting(), events: events}
	p := &fakePresenter{}
	if got := NewReversiInteractor(g, p).Undo(); got != "ok" {
		t.Fatalf("Undo() = %q, want ok", got)
	}
	if !reflect.DeepEqual(g.calls, []string{"undo", "take"}) || !reflect.DeepEqual(p.events[0], events) {
		t.Fatalf("calls=%v events=%v", g.calls, p.events)
	}
}

func TestInteractorResetAndNilDependencies(t *testing.T) {
	g := &fakeGame{setting: domain.NewReversiSetting()}
	p := &fakePresenter{}
	i := NewReversiInteractor(g, p)
	resetEvents := []domain.ReversiEvent{{Kind: domain.Wait, WaitMs: 7}}
	g.events = resetEvents
	if i.Reset() != "ok" {
		t.Fatal("reset response")
	}
	if !reflect.DeepEqual(p.events[0], resetEvents) {
		t.Fatalf("reset events got %v want %v", p.events[0], resetEvents)
	}
	if !reflect.DeepEqual(g.calls, []string{"reset", "take"}) {
		t.Fatalf("reset order %v", g.calls)
	}
	checkPanic := func(fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Error("expected nil dependency panic")
			}
		}()
		fn()
	}
	checkPanic(func() { NewReversiInteractor(nil, p) })
	checkPanic(func() { NewReversiInteractor(g, nil) })
}
