package info

import "testing"

func TestAssetModelGetStatus(t *testing.T) {
	t.Run("nil status returns empty string", func(t *testing.T) {
		a := AssetModel{}
		if got := a.GetStatus(); got != "" {
			t.Fatalf("expected empty string, got %q", got)
		}
	})

	t.Run("returns status value", func(t *testing.T) {
		a := AssetModel{Status: strPtr("spam")}
		if got := a.GetStatus(); got != "spam" {
			t.Fatalf("expected 'spam', got %q", got)
		}
	})
}
