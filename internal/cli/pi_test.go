package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/espcaa/sablier/internal/event"
	"github.com/espcaa/sablier/internal/store"
)

func TestPiHook(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SABLIER_HOME", home)
	t.Setenv("SABLIER_RUN_ID", "pi-test")
	t.Setenv("SABLIER_DEBUG", "")
	projectDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectDir, ".sablier-project"), []byte("test-project\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cwd, err := json.Marshal(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, payload := range []string{
		`"event":"session_start","session_id":"pi-session","model":"test-model"`,
		`"event":"prompt","prompt":"private test prompt"`,
		`"event":"agent_start","turn_id":"a"`,
		`"event":"prompt","prompt":"follow-up","queued":true`,
		`"event":"tool","tool":"read","duration_ms":42,"args":"private path"`,
		`"event":"agent_end","turn_id":"a","reason":"interrupted"`,
		`"event":"agent_start","turn_id":"b"`,
		`"event":"session_end","turn_id":"b"`,
	} {
		var out, stderr bytes.Buffer
		root := NewRootCmd()
		root.SetIn(strings.NewReader(`{"cwd":` + string(cwd) + `,` + payload + `}`))
		root.SetOut(&out)
		root.SetErr(&stderr)
		root.SetArgs([]string{"hook", "pi"})
		if err := root.Execute(); err != nil || out.Len() != 0 || stderr.Len() != 0 {
			t.Fatalf("unexpected hook output: %v, stdout=%q, stderr=%q", err, out.String(), stderr.String())
		}
	}

	ctx := context.Background()
	s, err := store.Open(filepath.Join(home, "sablier.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	es, err := s.Between(ctx, time.Time{}, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	var kinds []event.Kind
	for _, e := range es {
		kinds = append(kinds, e.Kind)
		if e.Source != event.SourceAdapter || e.Harness != "pi" || e.SessionID != "run:pi-test" || e.ProjectID != "test-project" {
			t.Fatalf("wrong event attribution: %+v", e)
		}
		if bytes.Contains(e.Data, []byte("private")) {
			t.Fatalf("private text in synced event data: %s", e.Data)
		}
	}
	want := []event.Kind{event.SessionStart, event.PromptSent, event.AgentTurnStart, event.PromptSent, event.ToolCall,
		event.Interrupt, event.AgentTurnEnd, event.AgentTurnStart, event.AgentTurnEnd, event.SessionEnd}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("event kinds = %v, want %v", kinds, want)
	}
	if p, err := s.Prompt(ctx, es[1].Seq); err != nil || p != "private test prompt" {
		t.Fatalf("local prompt = %q, err = %v", p, err)
	}
	for _, check := range []struct {
		i    int
		want any
	}{
		{0, &event.SessionStartData{Model: "test-model", HarnessSession: "pi-session"}},
		{4, &event.ToolCallData{Tool: event.ToolRead, DurationMs: 42}},
		{6, &event.AgentTurnEndData{TurnID: "a", Reason: "interrupted"}},
		{8, &event.AgentTurnEndData{TurnID: "b", Reason: "closed"}},
	} {
		p, err := es[check.i].Payload()
		if err != nil || !reflect.DeepEqual(p, check.want) {
			t.Fatalf("event %d payload = %+v (%v), want %+v", check.i, p, err, check.want)
		}
	}
	p, err := es[3].Payload()
	if data, ok := p.(*event.PromptSentData); err != nil || !ok || !data.Queued || data.Hash == "" {
		t.Fatalf("expected a hashed queued prompt, got %+v (%v)", p, err)
	}
}
