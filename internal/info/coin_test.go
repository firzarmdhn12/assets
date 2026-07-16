package info

import (
	"errors"
	"testing"

	"github.com/trustwallet/assets-go-libs/validation"
)

func TestValidateCoin(t *testing.T) {
	allowedTags := []string{"defi", "stablecoin"}

	validCoin := func() CoinModel {
		return CoinModel{
			Name:        strPtr("Some Coin"),
			Symbol:      strPtr("STC"),
			Type:        strPtr("coin"),
			Decimals:    intPtr(18),
			Description: strPtr("A valid description."),
			Website:     strPtr("https://example.com"),
			Explorer:    strPtr("https://example.com/explorer"),
			Status:      strPtr("active"),
			Tags:        []string{"defi"},
		}
	}

	t.Run("valid coin", func(t *testing.T) {
		if err := ValidateCoin(validCoin(), allowedTags); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("missing required key fails early", func(t *testing.T) {
		c := validCoin()
		c.Name = nil
		if err := ValidateCoin(c, allowedTags); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})

	t.Run("invalid type is reported", func(t *testing.T) {
		c := validCoin()
		c.Type = strPtr("token")
		if err := ValidateCoin(c, allowedTags); err == nil {
			t.Fatal("expected error for invalid type, got nil")
		}
	})

	t.Run("disallowed tag is reported", func(t *testing.T) {
		c := validCoin()
		c.Tags = []string{"scam"}
		if err := ValidateCoin(c, allowedTags); err == nil {
			t.Fatal("expected error for disallowed tag, got nil")
		}
	})

	t.Run("invalid status is reported", func(t *testing.T) {
		c := validCoin()
		c.Status = strPtr("bogus")
		if err := ValidateCoin(c, allowedTags); err == nil {
			t.Fatal("expected error for invalid status, got nil")
		}
	})
}
