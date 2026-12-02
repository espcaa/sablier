package harness

import (
	"context"
	"time"

	"github.com/espcaa/sablier/internal/event"
	"github.com/espcaa/sablier/internal/store"
)

// describes a built-in agent
type Adapter struct {
	ID, Command, Binary, Name string
	Prepare                   func(args []string) (Launch, error)
	Hook                      func(context.Context, *store.Store, []byte, time.Time, string) error
}

// describes how to invocate one agent
type Launch struct {
	Args, Env    []string
	Direct       bool
	SkipTracking bool
	Warning      error // nonfatal setup failure; launch anyway
	Cleanup      func()
	Watch        func(context.Context, Observation) (stop func())
}

// function must finish emitting before returning, so the runner can close its store.
type Observation struct {
	Session, Project string
	Salt             []byte
	Emit             func([]event.Event)
}
