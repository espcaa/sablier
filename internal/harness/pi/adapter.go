package pi

import (
	"os"

	"github.com/espcaa/sablier/internal/harness"
)

var Adapter = harness.Adapter{
	ID: Harness, Command: Harness, Binary: Harness, Name: "Pi",
	Prepare: prepare, Hook: Record,
}

func prepare(args []string) (harness.Launch, error) {
	track, direct := LaunchMode(args)
	plan := harness.Launch{Args: args, Direct: direct, SkipTracking: !track}
	if !track {
		return plan, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return plan, err
	}
	withExtension, cleanup, err := WithExtension(args)
	if err != nil {
		plan.Warning = err
		return plan, nil
	}
	plan.Args, plan.Env, plan.Cleanup = withExtension, []string{"SABLIER_PI_EXE=" + exe}, cleanup
	return plan, nil
}
