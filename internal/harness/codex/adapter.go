package codex

import (
	"os"

	"github.com/espcaa/sablier/internal/harness"
)

var Adapter = harness.Adapter{
	ID: Harness, Command: Harness, Binary: Harness, Name: "Codex",
	Prepare: prepare, Hook: Record,
}

func prepare(args []string) (harness.Launch, error) {
	exe, err := os.Executable()
	if err != nil {
		return harness.Launch{}, err
	}
	return harness.Launch{Args: WithHooks(exe, args)}, nil
}
