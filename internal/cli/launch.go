package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/espcaa/sablier/internal/event"
	"github.com/espcaa/sablier/internal/harness"
	"github.com/espcaa/sablier/internal/launcher"
	"github.com/espcaa/sablier/internal/paths"
	"github.com/espcaa/sablier/internal/project"
	"github.com/espcaa/sablier/internal/store"
	"github.com/spf13/cobra"
)

func newAgentCmd(a harness.Adapter) *cobra.Command {
	return &cobra.Command{
		Use:                a.Command + " [args...]",
		Short:              "run " + strings.ToLower(a.Name) + " through sablier",
		DisableFlagParsing: true, // everything goes to the agent, even --help
		RunE: func(cmd *cobra.Command, args []string) error {
			return exitWith(runAgent(a, args, cmd.ErrOrStderr()))
		},
	}
}

func runAgent(a harness.Adapter, args []string, warn io.Writer) (int, error) {
	plan, err := a.Prepare(args)
	if plan.Cleanup != nil {
		defer plan.Cleanup()
	}
	if err != nil {
		return 0, err
	}
	if plan.Warning != nil {
		fmt.Fprintf(warn, "sablier: not tracking %s's events: %v\n", a.Name, plan.Warning)
	}
	opts := launcher.Options{Env: plan.Env, Direct: plan.Direct}
	if plan.SkipTracking {
		return launcher.Run(a.Binary, plan.Args, opts)
	}

	id, err := launcher.NewRunID()
	if err != nil {
		return 0, err
	}
	ctx := context.Background()
	rec := newRecorder(ctx, a.ID, id, warn)
	stopSync := startAutoSync(rec.s, syncEvery, warn)
	updateNotice := startUpdateCheck(rec.s, time.Now())
	var stopWatch func()
	if plan.Watch != nil && rec.s != nil {
		salt, err := rec.s.Salt(ctx)
		if err != nil {
			fmt.Fprintf(warn, "sablier: not tracking %s's events: %v\n", a.Name, err)
		} else {
			stopWatch = plan.Watch(ctx, harness.Observation{
				Session: runSession(id), Project: rec.project, Salt: salt, Emit: rec.append,
			})
		}
	}

	opts.RunID, opts.OnTick, opts.OnFocus = id, rec.tick, rec.focus
	start := time.Now()
	code, err := launcher.Run(a.Binary, plan.Args, opts)
	if stopWatch != nil {
		stopWatch()
	}
	stopSync() // before close, it uses the store
	rec.checkAdapter(time.Since(start))
	if n := updateNotice(); n != "" {
		fmt.Fprintln(warn, n)
	}
	rec.close()
	return code, err
}

func exitWith(code int, err error) error {
	if err == nil && code != 0 {
		os.Exit(code)
	}
	return err
}

func runSession(runID string) string { return "run:" + runID }

type recorder struct {
	ctx     context.Context
	s       *store.Store // nil when tracking is off
	harness string
	runID   string
	project string
	warn    io.Writer

	mu      sync.Mutex
	failed  int
	lastErr error
}

func newRecorder(ctx context.Context, harness, runID string, warn io.Writer) *recorder {
	r := &recorder{ctx: ctx, harness: harness, runID: runID, warn: warn}

	dir, err := paths.DataDir()
	if err != nil {
		fmt.Fprintln(warn, "sablier: not tracking input:", err)
		return r
	}
	r.s, err = store.Open(filepath.Join(dir, "sablier.db"))
	if err != nil {
		fmt.Fprintln(warn, "sablier: not tracking input:", err)
		return r
	}

	if cwd, err := os.Getwd(); err == nil {
		r.project = project.Detect(cwd)
	}
	return r
}

func (r *recorder) tick(tk launcher.Tick) {
	r.save(event.InputTick, tk.At, event.InputTickData{
		WindowMs: tk.Window.Milliseconds(),
		Keys:     tk.Keys,
		Mouse:    tk.Mouse,
		Pasted:   tk.Pasted,
	})
}

func (r *recorder) focus(in bool, at time.Time) {
	r.save(event.Focus, at, event.FocusData{In: in})
}

func (r *recorder) save(kind event.Kind, at time.Time, data any) {
	if r.s == nil {
		return
	}
	e, err := event.New(kind, at, data)
	if err == nil {
		e.SessionID = runSession(r.runID)
		e.ProjectID = r.project
		e.Harness = r.harness
		e.Source = event.SourceLauncher
		_, err = r.s.Append(r.ctx, e)
	}
	if err != nil {
		r.mu.Lock()
		r.failed++
		r.lastErr = err
		r.mu.Unlock()
	}
}

// events from an adapter running in this process
func (r *recorder) append(es []event.Event) {
	for _, e := range es {
		if _, err := r.s.Append(r.ctx, e); err != nil {
			r.mu.Lock()
			r.failed++
			r.lastErr = err
			r.mu.Unlock()
		}
	}
}

func (r *recorder) checkAdapter(ran time.Duration) {
	if r.s == nil || ran < 10*time.Second {
		return
	}
	n, err := r.s.CountSession(r.ctx, runSession(r.runID), event.SourceAdapter)
	if err == nil && n == 0 {
		fmt.Fprintf(r.warn, "sablier: nothing came from %s besides input, this session is missing prompts and turns\n", r.harness)
	}
}

func (r *recorder) close() {
	if r.s == nil {
		return
	}
	r.mu.Lock()
	failed, lastErr := r.failed, r.lastErr
	r.mu.Unlock()
	if failed > 0 {
		fmt.Fprintf(r.warn, "sablier: %d events not saved: %v\n", failed, lastErr)
	}
	r.s.Close()
}
