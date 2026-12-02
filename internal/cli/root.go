// cmds here should stay thin: parse input, call into internal/core, format output
package cli

import (
	"os"

	"github.com/espcaa/sablier/internal/harness/registry"
	"github.com/espcaa/sablier/internal/update"
	"github.com/spf13/cobra"
)

// exported for tools/gendocs
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "sablier",
		Short: "track the time you spend coding with ai agents",
		Long: `sablier runs your ai coding agent and counts
the time you actually spend working with it.`,
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	root.AddCommand(
		newVersionCmd(),
		newHookCmd(),
		newTodayCmd(),
		newListProjectsCmd(),
		newVerifyCmd(),
		newLoginCmd(),
		newSyncCmd(),
		newStatusCmd(),
		newUpdateCmd(),
	)

	for adapter := range registry.All() {
		root.AddCommand(newAgentCmd(adapter))
	}
	return root
}

func Execute() error {
	if exe, err := os.Executable(); err == nil {
		update.Cleanup(exe)
	}
	return NewRootCmd().Execute()
}
