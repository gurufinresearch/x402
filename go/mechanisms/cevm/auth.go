package cevm

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	wauthtypes "github.com/cosmos/evm/x/wauth/types"
)

// CosmosAuthorizationToWauth converts the JSON payload form to the on-chain wauth Authorization.
func CosmosAuthorizationToWauth(a *CosmosAuthorization) (wauthtypes.Authorization, error) {
	var out wauthtypes.Authorization
	if a == nil {
		return out, fmt.Errorf("authorization is nil")
	}
	nonce, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(a.Nonce, "0x"), "0X"))
	if err != nil {
		return out, fmt.Errorf("nonce hex: %w", err)
	}
	coins, err := sdk.ParseCoinsNormalized(a.Coins)
	if err != nil {
		return out, fmt.Errorf("coins: %w", err)
	}
	var validAfter time.Time
	if a.ValidAfter != "" {
		validAfter, err = time.Parse(time.RFC3339, a.ValidAfter)
		if err != nil {
			return out, fmt.Errorf("valid_after: %w", err)
		}
	}
	validBefore, err := time.Parse(time.RFC3339, a.ValidBefore)
	if err != nil {
		return out, fmt.Errorf("valid_before: %w", err)
	}
	out.From = a.From
	out.To = a.To
	out.Coins = coins
	out.Nonce = nonce
	out.ValidAfter = validAfter
	out.ValidBefore = validBefore
	out.ChainId = a.ChainId
	out.Memo = a.Memo
	return out, nil
}

// WauthToCosmosAuthorization builds the JSON form from a wauth Authorization (for display / payloads).
func WauthToCosmosAuthorization(a wauthtypes.Authorization) CosmosAuthorization {
	nonceHex := hex.EncodeToString(a.Nonce)
	if n, err := wauthtypes.NonceFromBytes(a.Nonce); err == nil {
		nonceHex = n.String()
	}
	out := CosmosAuthorization{
		From:        a.From,
		To:          a.To,
		Coins:       a.Coins.String(),
		Nonce:       nonceHex,
		ValidBefore: a.ValidBefore.UTC().Format(time.RFC3339),
		ChainId:     a.ChainId,
		Memo:        a.Memo,
	}
	if !a.ValidAfter.IsZero() {
		out.ValidAfter = a.ValidAfter.UTC().Format(time.RFC3339)
	}
	return out
}
