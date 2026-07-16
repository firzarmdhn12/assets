package info

import (
	"errors"
	"testing"

	"github.com/trustwallet/assets-go-libs/validation"
	"github.com/trustwallet/go-primitives/coin"
)

func fullAssetModel() AssetModel {
	return AssetModel{
		Name:        strPtr("Some Token"),
		Symbol:      strPtr("STK"),
		Type:        strPtr("ERC20"),
		Decimals:    intPtr(18),
		Description: strPtr("Some description"),
		Website:     strPtr("https://example.com"),
		Explorer:    strPtr("https://etherscan.io/token/0x123"),
		Status:      strPtr("active"),
		ID:          strPtr("0x123"),
	}
}

func fullCoinModel() CoinModel {
	return CoinModel{
		Name:        strPtr("Some Coin"),
		Symbol:      strPtr("STC"),
		Type:        strPtr("coin"),
		Decimals:    intPtr(18),
		Description: strPtr("Some description"),
		Website:     strPtr("https://example.com"),
		Explorer:    strPtr("https://example.com/explorer"),
		Status:      strPtr("active"),
	}
}

func TestValidateAssetRequiredKeys(t *testing.T) {
	t.Run("all fields present", func(t *testing.T) {
		if err := ValidateAssetRequiredKeys(fullAssetModel()); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("missing field returns error", func(t *testing.T) {
		a := fullAssetModel()
		a.Name = nil
		err := ValidateAssetRequiredKeys(a)
		if err == nil {
			t.Fatal("expected error for missing name, got nil")
		}
		if !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})

	t.Run("empty string counts as missing", func(t *testing.T) {
		a := fullAssetModel()
		a.Symbol = strPtr("")
		if err := ValidateAssetRequiredKeys(a); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField for empty symbol, got %v", err)
		}
	})
}

func TestValidateCoinRequiredKeys(t *testing.T) {
	t.Run("all fields present", func(t *testing.T) {
		if err := ValidateCoinRequiredKeys(fullCoinModel()); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("missing decimals returns error", func(t *testing.T) {
		c := fullCoinModel()
		c.Decimals = nil
		if err := ValidateCoinRequiredKeys(c); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})
}

func TestValidateAssetType(t *testing.T) {
	tests := []struct {
		name      string
		assetType string
		chain     coin.Coin
		wantErr   bool
	}{
		{"valid ERC20 on ethereum", "ERC20", coin.Ethereum(), false},
		{"valid BEP20 on smartchain", "BEP20", coin.Smartchain(), false},
		{"chain mismatch", "ERC20", coin.Smartchain(), true},
		{"not allcaps", "erc20", coin.Ethereum(), true},
		{"unknown type", "NOTATYPE", coin.Ethereum(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAssetType(tt.assetType, tt.chain)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateAssetID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		address string
		wantErr bool
	}{
		{"exact match", "0xABC", "0xABC", false},
		{"case mismatch", "0xabc", "0xABC", true},
		{"different value", "0xabc", "0xdef", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAssetID(tt.id, tt.address)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateAssetDecimalsAccordingType(t *testing.T) {
	tests := []struct {
		name      string
		assetType string
		decimals  int
		wantErr   bool
	}{
		{"BEP2 with 8 decimals", "BEP2", 8, false},
		{"BEP2 with wrong decimals", "BEP2", 18, true},
		{"non-BEP2 any decimals", "ERC20", 6, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAssetDecimalsAccordingType(tt.assetType, tt.decimals)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateCoinType(t *testing.T) {
	if err := ValidateCoinType("coin"); err != nil {
		t.Fatalf("expected no error for 'coin', got %v", err)
	}
	if err := ValidateCoinType("token"); !errors.Is(err, validation.ErrInvalidField) {
		t.Fatalf("expected ErrInvalidField, got %v", err)
	}
}

func TestValidateTags(t *testing.T) {
	allowed := []string{"defi", "stablecoin", "nft"}

	t.Run("all allowed", func(t *testing.T) {
		if err := ValidateTags([]string{"defi", "nft"}, allowed); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("empty tags", func(t *testing.T) {
		if err := ValidateTags(nil, allowed); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("disallowed tag", func(t *testing.T) {
		if err := ValidateTags([]string{"defi", "scam"}, allowed); !errors.Is(err, validation.ErrInvalidField) {
			t.Fatalf("expected ErrInvalidField, got %v", err)
		}
	})
}

func TestValidateDecimals(t *testing.T) {
	tests := []struct {
		decimals int
		wantErr  bool
	}{
		{0, false},
		{18, false},
		{30, false},
		{31, true},
		{-1, true},
	}

	for _, tt := range tests {
		err := ValidateDecimals(tt.decimals)
		if tt.wantErr && err == nil {
			t.Fatalf("decimals %d: expected error, got nil", tt.decimals)
		}
		if !tt.wantErr && err != nil {
			t.Fatalf("decimals %d: expected no error, got %v", tt.decimals, err)
		}
	}
}

func TestValidateStatus(t *testing.T) {
	for _, s := range []string{"active", "spam", "abandoned"} {
		if err := ValidateStatus(s); err != nil {
			t.Fatalf("status %q: expected no error, got %v", s, err)
		}
	}
	if err := ValidateStatus("unknown"); !errors.Is(err, validation.ErrInvalidField) {
		t.Fatalf("expected ErrInvalidField, got %v", err)
	}
}

func TestValidateDescription(t *testing.T) {
	longDesc := make([]byte, 601)
	for i := range longDesc {
		longDesc[i] = 'a'
	}

	tests := []struct {
		name        string
		description string
		wantErr     bool
	}{
		{"normal", "A perfectly fine description.", false},
		{"too long", string(longDesc), true},
		{"newline", "line one\nline two", true},
		{"double space", "double  space", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDescription(tt.description)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateDescriptionWebsite(t *testing.T) {
	t.Run("dash description no website", func(t *testing.T) {
		if err := ValidateDescriptionWebsite("-", ""); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})
	t.Run("description with website", func(t *testing.T) {
		if err := ValidateDescriptionWebsite("hello", "https://example.com"); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})
	t.Run("description without website", func(t *testing.T) {
		if err := ValidateDescriptionWebsite("hello", ""); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})
}

func TestValidateLinks(t *testing.T) {
	t.Run("fewer than two links skips validation", func(t *testing.T) {
		if err := ValidateLinks([]Link{{Name: strPtr("bogus"), URL: strPtr("ftp://x")}}); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("valid links", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("github"), URL: strPtr("https://github.com/trustwallet")},
			{Name: strPtr("telegram"), URL: strPtr("https://t.me/example")},
		}
		if err := ValidateLinks(links); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})
}

func TestValidateLinksErrors(t *testing.T) {
	t.Run("missing name or url", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("github"), URL: strPtr("https://github.com/x")},
			{Name: nil, URL: strPtr("https://t.me/x")},
		}
		if err := ValidateLinks(links); !errors.Is(err, validation.ErrMissingField) {
			t.Fatalf("expected ErrMissingField, got %v", err)
		}
	})

	t.Run("disallowed link name", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("github"), URL: strPtr("https://github.com/x")},
			{Name: strPtr("myspace"), URL: strPtr("https://myspace.com/x")},
		}
		if err := ValidateLinks(links); err == nil {
			t.Fatal("expected error for disallowed link name, got nil")
		}
	})

	t.Run("wrong prefix for known key", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("github"), URL: strPtr("https://gitlab.com/x")},
			{Name: strPtr("telegram"), URL: strPtr("https://t.me/x")},
		}
		if err := ValidateLinks(links); err == nil {
			t.Fatal("expected error for wrong github prefix, got nil")
		}
	})

	t.Run("non-https url", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("blog"), URL: strPtr("http://example.com")},
			{Name: strPtr("docs"), URL: strPtr("https://example.com/docs")},
		}
		if err := ValidateLinks(links); err == nil {
			t.Fatal("expected error for non-https url, got nil")
		}
	})

	t.Run("medium must contain medium.com", func(t *testing.T) {
		links := []Link{
			{Name: strPtr("medium"), URL: strPtr("https://example.com")},
			{Name: strPtr("docs"), URL: strPtr("https://example.com/docs")},
		}
		if err := ValidateLinks(links); err == nil {
			t.Fatal("expected error for invalid medium url, got nil")
		}

		links[0].URL = strPtr("https://medium.com/@example")
		if err := ValidateLinks(links); err != nil {
			t.Fatalf("expected no error for valid medium url, got %v", err)
		}
	})
}

func TestValidateExplorer(t *testing.T) {
	t.Run("injective is always valid", func(t *testing.T) {
		if err := ValidateExplorer("anything", "name", coin.Nativeinjective(), "addr", "type"); err != nil {
			t.Fatalf("expected no error for injective, got %v", err)
		}
	})

	t.Run("matching explorer url", func(t *testing.T) {
		chain := coin.Ethereum()
		addr := "0x1234567890abcdef"
		expected, err := coin.GetCoinExploreURL(chain, addr, "ERC20")
		if err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		if err := ValidateExplorer(expected, "SomeName", chain, addr, "ERC20"); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("invalid explorer with no alternatives", func(t *testing.T) {
		chain := coin.Ethereum()
		addr := "0x1234567890abcdef"
		// Empty name yields no alternative urls, so validation returns nil.
		if err := ValidateExplorer("https://wrong.example/token/x", "", chain, addr, "ERC20"); err != nil {
			t.Fatalf("expected no error when no alternatives exist, got %v", err)
		}
	})

	t.Run("explorer matches an alternative url", func(t *testing.T) {
		chain := coin.Ethereum()
		addr := "0x1234567890abcdef"
		if err := ValidateExplorer("https://explorer.somename.io", "SomeName", chain, addr, "ERC20"); err != nil {
			t.Fatalf("expected no error for matching alternative, got %v", err)
		}
	})

	t.Run("invalid explorer with unmatched alternative", func(t *testing.T) {
		chain := coin.Ethereum()
		addr := "0x1234567890abcdef"
		if err := ValidateExplorer("https://wrong.example/token/x", "SomeName", chain, addr, "ERC20"); err == nil {
			t.Fatal("expected error for unmatched explorer, got nil")
		}
	})
}

func TestIsEmpty(t *testing.T) {
	if !isEmpty("") {
		t.Fatal("expected empty string to be empty")
	}
	if isEmpty("x") {
		t.Fatal("expected non-empty string to not be empty")
	}
}
