package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/espcaa/sablier/internal/event"
	"github.com/espcaa/sablier/internal/harness"
	"github.com/espcaa/sablier/internal/launcher"
	"github.com/espcaa/sablier/internal/project"
	"github.com/espcaa/sablier/internal/store"
)

func TestRunAgentStopsWatcherAndCleansUpWhenLaunchFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SABLIER_HOME", home)
	t.Setenv("SABLIER_CONFIG", filepath.Join(home, "missing-config"))
	var session string
	var stopped, cleaned bool
	a := harness.Adapter{ID: "test", Binary: filepath.Join(home, "missing-agent"), Prepare: func(args []string) (harness.Launch, error) {
		return harness.Launch{
			Args: args,
			Watch: func(_ context.Context, obs harness.Observation) func() {
				session = obs.Session
				if session == "" || obs.Project == "" || len(obs.Salt) == 0 {
					t.Fatalf("watcher did not receive run metadata: %+v", obs)
				}
				return func() {
					stopped = true
					em := harness.Emitter{Harness: "test", Session: session, Project: obs.Project}
					obs.Emit([]event.Event{em.Event(event.SessionEnd, time.Now(), event.SessionEndData{Reason: "exit"})})
				}
			},
			Cleanup: func() { cleaned = stopped },
		}, nil
	}}
	var warn bytes.Buffer
	if _, err := runAgent(a, nil, &warn); err == nil || !cleaned || warn.Len() > 0 {
		t.Fatalf("launch error=%v, stopped=%v, cleaned=%v, warnings=%q", err, stopped, cleaned, warn.String())
	}
	s, err := store.Open(filepath.Join(home, "sablier.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n, err := s.CountSession(context.Background(), session, event.SourceAdapter); err != nil || n != 1 {
		t.Fatalf("watcher's final event wasn't saved: count=%d, err=%v", n, err)
	}
}

func TestRunAgentSkipsTracking(t *testing.T) {
	home := filepath.Join(t.TempDir(), "data")
	t.Setenv("SABLIER_HOME", home)
	a := harness.Adapter{Binary: filepath.Join(home, "missing-agent"), Prepare: func(args []string) (harness.Launch, error) {
		return harness.Launch{Args: args, SkipTracking: true}, nil
	}}
	if _, err := runAgent(a, nil, &bytes.Buffer{}); err == nil {
		t.Fatal("expected launch to fail")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatalf("pass-through touched the tracking directory: %v", err)
	}
}

func TestRecorder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SABLIER_HOME", home)
	ctx := context.Background()
	now := time.Now()

	var warn bytes.Buffer
	rec := newRecorder(ctx, "some-harness", "r1", &warn)
	rec.tick(launcher.Tick{At: now, Window: 10 * time.Second, Keys: 7, Mouse: 3, Pasted: true})
	rec.focus(false, now.Add(time.Second))
	rec.close()
	if warn.Len() != 0 {
		t.Fatalf("unexpected warning: %s", warn.String())
	}

	s, err := store.Open(filepath.Join(home, "sablier.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	events, err := s.Between(ctx, now.Add(-time.Minute), now.Add(time.Minute))
	if err != nil || len(events) != 2 {
		t.Fatalf("got %d events, %v", len(events), err)
	}
	e := events[0]
	if e.Kind != event.InputTick || e.SessionID != "run:r1" || e.Harness != "some-harness" || e.Source != event.SourceLauncher || e.ProjectID == "" {
		t.Fatalf("bad envelope: %+v", e)
	}
	p, _ := e.Payload()
	if d := p.(*event.InputTickData); d.Keys != 7 || d.Mouse != 3 || !d.Pasted || d.WindowMs != 10000 {
		t.Fatalf("bad payload: %+v", d)
	}
	f := events[1]
	if fp, _ := f.Payload(); f.Kind != event.Focus || fp.(*event.FocusData).In || f.SessionID != "run:r1" {
		t.Fatalf("bad focus event: %+v", f)
	}

	cwd, _ := os.Getwd()
	if e.ProjectID != project.Detect(cwd) {
		t.Fatalf("project %q, want the launch folder's", e.ProjectID)
	}
}
