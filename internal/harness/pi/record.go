package pi

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/espcaa/sablier/internal/event"
	"github.com/espcaa/sablier/internal/harness"
	"github.com/espcaa/sablier/internal/project"
	"github.com/espcaa/sablier/internal/store"
)

const Harness = "pi"

type hook struct {
	Event      string `json:"event"`
	Cwd        string `json:"cwd"`
	SessionID  string `json:"session_id"`
	Model      string `json:"model"`
	Prompt     string `json:"prompt"`
	Queued     bool   `json:"queued"`
	TurnID     string `json:"turn_id"`
	Reason     string `json:"reason"`
	Tool       string `json:"tool"`
	DurationMs int64  `json:"duration_ms"`
}

func Record(ctx context.Context, s *store.Store, raw []byte, now time.Time, session string) error {
	var h hook
	if err := json.Unmarshal(raw, &h); err != nil {
		return fmt.Errorf("decode pi hook: %w", err)
	}
	em := harness.Emitter{Harness: Harness, Session: session, Project: project.Detect(h.Cwd)}
	if h.Event == "prompt" {
		var err error
		em.Salt, err = s.Salt(ctx)
		if err != nil {
			return err
		}
	}
	es := h.events(em, now)
	if len(es) == 0 {
		return nil
	}
	return s.Update(ctx, func(tx *store.Tx) error {
		for _, e := range es {
			if _, err := tx.Append(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
}

func (h hook) events(em harness.Emitter, at time.Time) (out []event.Event) {
	emit := func(kind event.Kind, data any) {
		out = append(out, em.Event(kind, at, data))
	}
	endTurn := func(reason string) {
		if h.TurnID != "" {
			emit(event.AgentTurnEnd, event.AgentTurnEndData{TurnID: h.TurnID, Reason: reason})
		}
	}

	switch h.Event {
	case "session_start":
		emit(event.SessionStart, event.SessionStartData{HarnessSession: h.SessionID, Model: h.Model})
	case "session_end":
		endTurn("closed")
		emit(event.SessionEnd, event.SessionEndData{Reason: "exit"})
	case "prompt":
		out = append(out, em.Prompt(at, h.Prompt, h.Queued))
	case "agent_start":
		if h.TurnID != "" {
			emit(event.AgentTurnStart, event.AgentTurnStartData{TurnID: h.TurnID})
		}
	case "agent_end":
		switch h.Reason {
		case "interrupted":
			emit(event.Interrupt, event.InterruptData{})
			endTurn("interrupted")
		case "error":
			endTurn("error")
		default:
			endTurn("done")
		}
	case "tool":
		emit(event.ToolCall, event.ToolCallData{Tool: category(h.Tool), DurationMs: max(0, h.DurationMs)})
	}
	return out
}

func category(name string) event.ToolCategory {
	switch name {
	case "bash", "powershell":
		return event.ToolShell
	case "edit", "write":
		return event.ToolEdit
	case "read", "grep", "find", "ls":
		return event.ToolRead
	default:
		return event.ToolOther
	}
}
