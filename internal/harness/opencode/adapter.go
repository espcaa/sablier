package opencode

import (
	"context"
	"time"

	"github.com/espcaa/sablier/internal/harness"
	"github.com/espcaa/sablier/internal/project"
)

var Adapter = harness.Adapter{
	ID: Harness, Command: Harness, Binary: Harness, Name: "opencode",
	Prepare: prepare,
}

func prepare(args []string) (harness.Launch, error) {
	if !RunsSession(args) {
		return harness.Launch{Args: args, SkipTracking: true}, nil
	}
	srv, err := Start(Harness)
	if err != nil {
		return harness.Launch{}, err
	}
	return harness.Launch{Args: WithServer(srv.URL, args), Env: srv.Env(), Cleanup: srv.Stop, Watch: srv.observe}, nil
}

func (s *Server) observe(ctx context.Context, obs harness.Observation) func() {
	m := &Mapper{Salt: obs.Salt, Session: obs.Session, Project: project.Detect, Default: obs.Project}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Watch(ctx, func(e Event) { obs.Emit(m.Map(e)) })
	}()
	return func() {
		s.Stop() // let the server send its final events before canceling the stream
		cancel()
		<-done
		obs.Emit(m.Close(time.Now()))
	}
}
