package claude

import (
	"os"

	"github.com/espcaa/sablier/internal/harness"
)

var Adapter = harness.Adapter{
	ID: Harness, Command: "claude", Binary: "claude", Name: "Claude Code",
	Prepare: prepare, Hook: Record,
}

func prepare(args []string) (harness.Launch, error) {
	exe, err := os.Executable()
	if err != nil {
		return harness.Launch{}, err
	}
	args, err = WithHooks(exe, args)
	return harness.Launch{Args: args}, err
}
