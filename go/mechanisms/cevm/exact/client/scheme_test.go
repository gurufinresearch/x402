package client

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"

	"github.com/gurufinresearch/x402/go/mechanisms/cevm"
	"github.com/gurufinresearch/x402/go/types"
)

func TestExactCevmScheme_CreatePaymentPayload(t *testing.T) {
	priv, err := crypto.GenerateKey()
	require.NoError(t, err)
	pkHex := hex.EncodeToString(crypto.FromECDSA(priv))

	signer, err := cevm.NewClientSignerFromPrivateKey(pkHex, "cosmos")
	require.NoError(t, err)

	toAddr := sdk.AccAddress([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 22})

	scheme := NewExactCevmScheme(signer)
	ctx := context.Background()

	req := types.PaymentRequirements{
		Scheme:            cevm.SchemeExact,
		Network:           "cosmos:9001",
		Asset:             "atest",
		Amount:            "1000000000000000000",
		PayTo:             toAddr.String(),
		MaxTimeoutSeconds: 120,
		Extra:             map[string]interface{}{"wauthChainId": "9001"},
	}

	payload, err := scheme.CreatePaymentPayload(ctx, req)
	require.NoError(t, err)
	require.Equal(t, 2, payload.X402Version)

	inner, err := cevm.CosmosPayloadFromMap(payload.Payload)
	require.NoError(t, err)
	require.Equal(t, signer.Bech32Address(), inner.Authorization.From)
	require.Equal(t, toAddr.String(), inner.Authorization.To)
	require.Contains(t, inner.Authorization.Coins, "1000000000000000000")
	require.Contains(t, inner.Authorization.Coins, "atest")

	wauthAuth, err := cevm.CosmosAuthorizationToWauth(&inner.Authorization)
	require.NoError(t, err)

	sig, err := hex.DecodeString(inner.Signature)
	require.NoError(t, err)
	ok, err := cevm.VerifyWauthAuthorizationSignature(wauthAuth, sig, priv)
	require.NoError(t, err)
	require.True(t, ok)

	_, err = time.Parse(time.RFC3339, inner.Authorization.ValidBefore)
	require.NoError(t, err)
}

func TestExactCevmScheme_CreatePaymentPayload_hexPayTo(t *testing.T) {
	priv, err := crypto.GenerateKey()
	require.NoError(t, err)
	pkHex := hex.EncodeToString(crypto.FromECDSA(priv))

	signer, err := cevm.NewClientSignerFromPrivateKey(pkHex, "cosmos")
	require.NoError(t, err)

	recipient20 := []byte{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3}
	wantBech32, err := cevm.EncodeBech32Address("cosmos", recipient20)
	require.NoError(t, err)
	payToHex := "0x" + hex.EncodeToString(recipient20)

	scheme := NewExactCevmScheme(signer)
	ctx := context.Background()

	req := types.PaymentRequirements{
		Scheme:            cevm.SchemeExact,
		Network:           "cosmos:9001",
		Asset:             "atest",
		Amount:            "1000000000000000000",
		PayTo:             payToHex,
		MaxTimeoutSeconds: 120,
		Extra:             map[string]interface{}{"wauthChainId": "9001"},
	}

	payload, err := scheme.CreatePaymentPayload(ctx, req)
	require.NoError(t, err)

	inner, err := cevm.CosmosPayloadFromMap(payload.Payload)
	require.NoError(t, err)
	require.Equal(t, wantBech32, inner.Authorization.To)
}

func TestNormalizePayTo(t *testing.T) {
	signerBech32, err := cevm.EncodeBech32Address("cosmos", make([]byte, 20))
	require.NoError(t, err)
	hexAddr := "0x0000000000000000000000000000000000000001"
	got, err := normalizePayTo(hexAddr, signerBech32)
	require.NoError(t, err)
	require.NotEqual(t, hexAddr, got)
	dec, err := cevm.DecodeBech32Address(got)
	require.NoError(t, err)
	require.Len(t, dec, 20)
	require.Equal(t, byte(1), dec[19])

	_, err = normalizePayTo("not-bech32-not-hex", signerBech32)
	require.Error(t, err)
}
