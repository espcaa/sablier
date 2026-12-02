// Package registry is the explicit list of agents supported by Sablier.
package registry

import (
	"iter"
	"slices"

	"github.com/espcaa/sablier/internal/harness"
	"github.com/espcaa/sablier/internal/harness/claude"
	"github.com/espcaa/sablier/internal/harness/codex"
	"github.com/espcaa/sablier/internal/harness/opencode"
	"github.com/espcaa/sablier/internal/harness/pi"
)

var adapters = []harness.Adapter{claude.Adapter, opencode.Adapter, codex.Adapter, pi.Adapter}

func All() iter.Seq[harness.Adapter] { return slices.Values(adapters) }

func ByCommand(name string) (harness.Adapter, bool) {
	for _, a := range adapters {
		if a.Command == name {
			return a, true
		}
	}
	return harness.Adapter{}, false
}

func Name(id string) string {
	for _, a := range adapters {
		if a.ID == id {
			return a.Name
		}
	}
	return id
}
