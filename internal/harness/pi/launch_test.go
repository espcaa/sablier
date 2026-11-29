package pi

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestLaunchMode(t *testing.T) {
	for _, tt := range []struct {
		args          string
		track, direct bool
	}{
		{"", true, false},
		{"--continue", true, false},
		{"--print list", true, true},
		{"--mode json", true, true},
		{"--mode rpc", true, true},
		{"--mode text", true, false},
		{"--help", false, true},
		{"-v", false, true},
		{"--offline --list-models", false, true},
		{"--export in.jsonl out.html", false, true},
		{"install npm:pkg", false, true},
		{"--agent-dir config auth login example", false, true},
		{"--agent-dir=config list", false, true},
		{"-- --help", true, false},
		{"--system-prompt --help", true, false},
		{"--name --print", true, false},
	} {
		t.Run(tt.args, func(t *testing.T) {
			track, direct := LaunchMode(strings.Fields(tt.args))
			if track != tt.track || direct != tt.direct {
				t.Fatalf("got (%v, %v), want (%v, %v)", track, direct, tt.track, tt.direct)
			}
		})
	}
}

func TestWithExtension(t *testing.T) {
	args := []string{"--extension", "other.ts", "--", "hello world"}
	got, cleanup, err := WithExtension(args)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	if got[0] != "--extension" || !reflect.DeepEqual(got[2:], args) {
		t.Fatalf("arguments not preserved: %q", got)
	}
	b, err := os.ReadFile(got[1])
	if err != nil || !bytes.Equal(b, extension) {
		t.Fatalf("embedded extension not written: %v", err)
	}
	cleanup()
	if _, err := os.Stat(got[1]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("extension not cleaned up: %v", err)
	}
}
