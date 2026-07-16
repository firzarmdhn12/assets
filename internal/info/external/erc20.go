package external

import (
	"strconv"
)

const ethAPIURL = "https://api.ethplorer.io/getTokenInfo/%s?apiKey=freekey"

type TokenInfoERC20 struct {
	Decimals     string `json:"decimals"`
	HoldersCount int    `json:"holdersCount"`
}

func GetTokenInfoForERC20(tokenID string) (*TokenInfo, error) {
	result, err := fetchTokenInfo[TokenInfoERC20](ethAPIURL, tokenID)
	if err != nil {
		return nil, err
	}

	decimals, err := strconv.Atoi(result.Decimals)
	if err != nil {
		return nil, err
	}

	return &TokenInfo{
		Decimals:     decimals,
		HoldersCount: result.HoldersCount,
	}, nil
}
