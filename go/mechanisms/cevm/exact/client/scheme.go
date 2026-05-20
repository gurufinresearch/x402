package client

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	wauthtypes "github.com/cosmos/evm/x/wauth/types"

	"github.com/gurufinresearch/x402/go/mechanisms/cevm"
	"github.com/gurufinresearch/x402/go/types"
)

// ExactCevmScheme implements SchemeNetworkClient for Cosmos/EVM wauth (MsgTransferWithAuthorization) networks.
type ExactCevmScheme struct {
	signer cevm.ClientCevmSigner
}

// NewExactCevmScheme returns a client scheme for CAIP-2 networks "cosmos:…" using wauth off-chain signatures.
func NewExactCevmScheme(signer cevm.ClientCevmSigner) *ExactCevmScheme {
	return &ExactCevmScheme{signer: signer}
}

// Scheme returns the x402 scheme identifier (same as EVM exact: "exact").
func (c *ExactCevmScheme) Scheme() string { return cevm.SchemeExact }

// CreatePaymentPayload builds a v2 payload with authorization + signature.
// requirements.Amount must use the fixed price scale [cevm.PriceDecimals]: 10^18 base units per 1 whole unit (e.g. 1 USD).
func (c *ExactCevmScheme) CreatePaymentPayload(
	ctx context.Context,
	requirements types.PaymentRequirements,
) (types.PaymentPayload, error) {
	if requirements.Scheme != cevm.SchemeExact {
		return types.PaymentPayload{}, fmt.Errorf("unsupported scheme %q", requirements.Scheme)
	}
	if _, _, err := cevm.ParseCosmosEVMNetwork(string(requirements.Network)); err != nil {
		return types.PaymentPayload{}, err
	}

	payToBech32, err := normalizePayTo(requirements.PayTo, c.signer.Bech32Address())
	if err != nil {
		return types.PaymentPayload{}, err
	}

	chainID, err := cevm.WauthChainIDFromRequirements(string(requirements.Network), requirements.Extra)
	if err != nil {
		return types.PaymentPayload{}, err
	}

	coinsStr := requirements.Amount + requirements.Asset
	if _, err := sdk.ParseCoinsNormalized(coinsStr); err != nil {
		return types.PaymentPayload{}, fmt.Errorf("invalid amount/asset for coins string %q: %w", coinsStr, err)
	}

	fromAddr, err := sdk.AccAddressFromBech32(c.signer.Bech32Address())
	if err != nil {
		return types.PaymentPayload{}, fmt.Errorf("signer address: %w", err)
	}
	toAddr, err := sdk.AccAddressFromBech32(payToBech32)
	if err != nil {
		return types.PaymentPayload{}, fmt.Errorf("payTo: %w", err)
	}

	coinStr, err := sdk.ParseCoinsNormalized(coinsStr)
	if err != nil {
		return types.PaymentPayload{}, err
	}

	nonceBytes := make([]byte, wauthtypes.NonceSize)
	if _, err := rand.Read(nonceBytes); err != nil {
		return types.PaymentPayload{}, fmt.Errorf("nonce: %w", err)
	}
	nonce, err := wauthtypes.NonceFromBytes(nonceBytes)
	if err != nil {
		return types.PaymentPayload{}, err
	}

	windowSec := int64(requirements.MaxTimeoutSeconds)
	if windowSec < 1 {
		windowSec = 1
	}
	if windowSec > cevm.DefaultMaxWauthWindowSec {
		windowSec = cevm.DefaultMaxWauthWindowSec
	}

	now := time.Now().UTC().Truncate(time.Second)
	validAfter := now.Add(-time.Duration(cevm.DefaultValidAfterSkew) * time.Second)
	validBefore := validAfter.Add(time.Duration(windowSec) * time.Second)

	auth := wauthtypes.NewAuthorization(
		fromAddr,
		toAddr,
		coinStr,
		nonce,
		validAfter,
		validBefore,
		chainID,
		"",
	)

	sig, err := c.signer.SignWauthAuthorization(ctx, auth)
	if err != nil {
		return types.PaymentPayload{}, fmt.Errorf("sign authorization: %w", err)
	}

	cosmosAuth := cevm.WauthToCosmosAuthorization(auth)
	payload := &cevm.ExactCosmosPayload{
		Signature:     hex.EncodeToString(sig),
		Authorization: cosmosAuth,
	}

	return types.PaymentPayload{
		X402Version: 2,
		Payload:     payload.ToMap(),
	}, nil
}

// normalizePayTo accepts a Cosmos bech32 account address or a 20-byte hex address (0x-prefixed or raw 40 hex chars).
// Hex addresses are encoded to bech32 using the same HRP as the signer (same chain account prefix).
func normalizePayTo(payTo, signerBech32 string) (string, error) {
	payTo = strings.TrimSpace(payTo)
	if payTo == "" {
		return "", fmt.Errorf("payTo is empty")
	}

	if isHexAddress20(payTo) {
		raw, err := hexDecode20(payTo)
		if err != nil {
			return "", fmt.Errorf("payTo hex decode: %w", err)
		}
		hrp, err := cevm.Bech32HRP(signerBech32)
		if err != nil {
			return "", fmt.Errorf("signer address for bech32 HRP: %w", err)
		}
		out, err := cevm.EncodeBech32Address(hrp, raw)
		if err != nil {
			return "", fmt.Errorf("payTo bech32 encode: %w", err)
		}
		return out, nil
	}

	if _, err := sdk.AccAddressFromBech32(payTo); err != nil {
		return "", fmt.Errorf("payTo must be bech32 or 20-byte hex: %w", err)
	}
	return payTo, nil
}

func isHexAddress20(s string) bool {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "0x"), "0X")
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

func hexDecode20(s string) ([]byte, error) {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "0x"), "0X")
	if len(s) != 40 {
		return nil, fmt.Errorf("want 40 hex characters, got %d", len(s))
	}
	return hex.DecodeString(s)
}
