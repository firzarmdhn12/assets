package info

import (
	"testing"
)

func TestExplorerURLAlternatives(t *testing.T) {
	t.Run("empty name returns no alternatives", func(t *testing.T) {
		got := explorerURLAlternatives("ethereum", "")
		if len(got) != 0 {
			t.Fatalf("expected no alternatives, got %v", got)
		}
	})

	t.Run("name is normalized into urls", func(t *testing.T) {
		got := explorerURLAlternatives("somechain", "My Token (New)")
		want := map[string]bool{
			"https://explorer.mytokennew.io": true,
			"https://scan.mytokennew.io":     true,
		}
		if len(got) != len(want) {
			t.Fatalf("expected %d alternatives, got %d: %v", len(want), len(got), got)
		}
		for _, u := range got {
			if !want[u] {
				t.Fatalf("unexpected alternative url: %s", u)
			}
		}
	})
}

func TestLinkNameAllowed(t *testing.T) {
	for _, name := range []string{"github", "telegram", "medium", "docs"} {
		if !linkNameAllowed(name) {
			t.Fatalf("expected %q to be allowed", name)
		}
	}
	for _, name := range []string{"myspace", "", "GitHub"} {
		if linkNameAllowed(name) {
			t.Fatalf("expected %q to be disallowed", name)
		}
	}
}

func TestSupportedLinkNames(t *testing.T) {
	names := supportedLinkNames()
	if len(names) != len(allowedLinkKeys) {
		t.Fatalf("expected %d names, got %d", len(allowedLinkKeys), len(names))
	}

	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[n] = true
	}
	for k := range allowedLinkKeys {
		if !set[k] {
			t.Fatalf("expected supported names to contain %q", k)
		}
	}
}
