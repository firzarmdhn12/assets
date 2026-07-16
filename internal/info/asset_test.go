package info

import (
	"errors"
	"testing"

	"github.com/trustwallet/assets-go-libs/validation"
	"github.com/trustwallet/go-primitives/coin"
)

func TestValidateAsset(t *testing.T) {
	chain := coin.Ethereum()
	addr := "0x1234567890abcdef"

	validAsset := func() AssetModel {
		explorer, _ := coin.GetCoinExploreURL(chain, addr, "ERC20")
		return AssetModel{
			Name:        strPtr("Some Token"),
			Symbol:      strPtr("STK"),
			Type:        strPtr("ERC20"),
			Decimals:    intPtr(18),
			Description: strPtr("A valid description."),
			Website:     strPtr("https://example.com"),
			Explorer:    strPtr(explorer),
			Status:      strPtr("active"),
			ID:          strPtr(addr),
		}
	}

	t.Run("valid asset", func(t *testing.T) {
		if err := ValidateAsset(validAsset(), chain, addr); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("missing required key fails early", func(t *testing.T) {
		a := validAsset()
		a.Symbol = nil
		if err := ValidateAsset(a, chain, addr); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})

	t.Run("invalid id is reported", func(t *testing.T) {
		a := validAsset()
		a.ID = strPtr("0xdifferent")
		if err := ValidateAsset(a, chain, addr); err == nil {
			t.Fatal("expected error for mismatched id, got nil")
		}
	})

	t.Run("invalid status is reported", func(t *testing.T) {
		a := validAsset()
		a.Status = strPtr("bogus")
		if err := ValidateAsset(a, chain, addr); err == nil {
			t.Fatal("expected error for invalid status, got nil")
		}
	})

	t.Run("invalid decimals is reported", func(t *testing.T) {
		a := validAsset()
		a.Decimals = intPtr(99)
		if err := ValidateAsset(a, chain, addr); err == nil {
			t.Fatal("expected error for invalid decimals, got nil")
		}
	})
}
