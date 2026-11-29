package pi

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

//go:embed extension.ts
var extension []byte

func WithExtension(args []string) ([]string, func(), error) {
	dir, err := os.MkdirTemp("", "sablier-pi-*")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	path := filepath.Join(dir, "sablier.ts")
	if err := os.WriteFile(path, extension, 0o600); err != nil {
		cleanup()
		return nil, nil, err
	}
	return append([]string{"--extension", path}, args...), cleanup, nil
}

func LaunchMode(args []string) (track, direct bool) {
	for len(args) > 0 {
		if strings.HasPrefix(args[0], "--agent-dir=") {
			args = args[1:]
		} else if args[0] == "--agent-dir" && len(args) > 1 {
			args = args[2:]
		} else {
			break
		}
	}
	if len(args) > 0 {
		switch args[0] {
		case "install", "remove", "uninstall", "update", "list", "config", "auth", "mcp":
			return false, true
		}
	}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--":
			return true, direct
		case "--help", "-h", "--version", "-v", "--list-models", "--export":
			return false, true
		case "--print", "-p":
			direct = true
		case "--mode":
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				direct = direct || args[i] == "json" || args[i] == "rpc"
			}
		case "--agent-dir", "--provider", "--model", "--api-key", "--system-prompt", "--append-system-prompt",
			"--name", "-n", "--session", "--session-id", "--fork", "--session-dir", "--models", "--tools", "-t",
			"--exclude-tools", "-xt", "--thinking", "--extension", "-e", "--skill", "--prompt-template",
			"--theme", "--use-theme", "--tui-mode":
			i++
		}
	}
	return true, direct
}
