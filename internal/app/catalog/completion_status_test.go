package catalog

import (
	"duckcat/internal/app/host"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCompletionStatusDelayAndCancellation(t *testing.T) {
	a := &Module{Host: &host.Host{}, CompletionLoading: true}
	tester := ui.NewTester(func(c *ui.Context) {
		if a.completionStartedAt.IsZero() && a.CompletionLoading {
			a.completionStartedAt = c.Now()
		}
		a.CompletionStatusView(c)
	}, 300, 26)
	assertVisible := func(want bool) {
		t.Helper()
		if _, got := tester.Find("Loading completions"); got != want {
			t.Fatalf("loading status visible = %v, want %v", got, want)
		}
	}
	assertVisible(false)
	tester.Advance(149 * time.Millisecond)
	assertVisible(false)
	tester.Advance(2 * time.Millisecond)
	assertVisible(true)
	a.CancelCompletionLoad()
	tester.Frame()
	assertVisible(false)
	// A new request gets a fresh quiet period, and a fast completion must not
	// reappear when an earlier request's scheduled reveal frame arrives.
	a.CompletionLoading = true
	tester.Frame()
	assertVisible(false)
	tester.Advance(149 * time.Millisecond)
	assertVisible(false)
	a.CancelCompletionLoad()
	tester.Frame()
	tester.Advance(time.Second)
	assertVisible(false)
}
