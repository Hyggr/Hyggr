package config

import (
	"slices"
	"testing"
)

func TestDisabledPlugins(t *testing.T) {
	for value, want := range map[string][]string{
		"":                    {},
		"wheel":               {"wheel"},
		" wheel , movies ,, ": {"wheel", "movies"},
	} {
		t.Setenv("HYGGR_DISABLED_PLUGINS", value)
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(c.DisabledPlugins, want) {
			t.Errorf("HYGGR_DISABLED_PLUGINS=%q: got %q, want %q", value, c.DisabledPlugins, want)
		}
	}
}
