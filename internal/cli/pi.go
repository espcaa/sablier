package cli

import (
	"fmt"
	"os"

	"github.com/espcaa/sablier/internal/harness/pi"
	"github.com/espcaa/sablier/internal/launcher"
	"github.com/spf13/cobra"
)

func newPiCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "pi [args...]",
		Short:              "run pi through sablier",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			track, direct := pi.LaunchMode(args)
			if !track {
				return exitWith(launcher.Run(pi.Harness, args, launcher.Options{Direct: direct}))
			}
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			withExtension, cleanup, err := pi.WithExtension(args)
			h := harnessRun{harness: pi.Harness, binary: pi.Harness, args: args, direct: direct}
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "sablier: not tracking Pi's events:", err)
			} else {
				h.args, h.env = withExtension, []string{"SABLIER_PI_EXE=" + exe}
			}
			code, err := runHarness(cmd, h)
			if cleanup != nil {
				cleanup() // exitWith may call os.Exit
			}
			return exitWith(code, err)
		},
	}
}
