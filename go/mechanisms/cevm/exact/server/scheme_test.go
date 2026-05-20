package server

import (
	"context"
	"testing"

	x402 "github.com/gurufinresearch/x402/go"
	"github.com/gurufinresearch/x402/go/mechanisms/cevm"
	"github.com/gurufinresearch/x402/go/types"

	"github.com/stretchr/testify/require"
)

const testNetwork = "cosmos:test-402"

func registerTestNetwork(t *testing.T) {
	t.Helper()
	cevm.NetworkConfigs[testNetwork] = cevm.NetworkConfig{
		DefaultAsset: cevm.AssetInfo{
			Denom:    "ukrgx",
			Decimals: 6,
			Name:     "KRGX",
		},
		WauthChainID: "test-402",
	}
	t.Cleanup(func() {
		delete(cevm.NetworkConfigs, testNetwork)
	})
}

func TestExactCevmScheme_ParsePrice_map(t *testing.T) {
	s := NewExactCevmScheme()
	got, err := s.ParsePrice(map[string]interface{}{
		"amount": "1000000000000000000",
		"asset":  "ukrgx",
	}, testNetwork)
	require.NoError(t, err)
	require.Equal(t, "1000000000000000000", got.Amount)
	require.Equal(t, "ukrgx", got.Asset)
	require.Equal(t, cevm.PriceDecimals, got.Extra["decimals"])
}

func TestExactCevmScheme_ParsePrice_defaultMoney(t *testing.T) {
	registerTestNetwork(t)
	s := NewExactCevmScheme()
	got, err := s.ParsePrice(1.5, testNetwork)
	require.NoError(t, err)
	require.Equal(t, "ukrgx", got.Asset)
	require.Equal(t, "1500000000000000000", got.Amount)
	require.Equal(t, "KRGX", got.Extra["name"])
	require.Equal(t, "test-402", got.Extra["wauthChainId"])
	require.Equal(t, cevm.PriceDecimals, got.Extra["decimals"])
}

func TestExactCevmScheme_ParsePrice_unsupportedNetwork(t *testing.T) {
	s := NewExactCevmScheme()
	_, err := s.ParsePrice(1.0, "eip155:1")
	require.Error(t, err)
}

func TestExactCevmScheme_EnhancePaymentRequirements(t *testing.T) {
	registerTestNetwork(t)
	s := NewExactCevmScheme()

	payTo, encErr := cevm.EncodeBech32Address("cosmos", make([]byte, 20))
	require.NoError(t, encErr)

	req := types.PaymentRequirements{
		Scheme:            cevm.SchemeExact,
		Network:           testNetwork,
		Asset:             "",
		Amount:            "1.0",
		PayTo:             payTo,
		MaxTimeoutSeconds: 300,
	}

	out, err := s.EnhancePaymentRequirements(context.Background(), req, types.SupportedKind{}, nil)
	require.NoError(t, err)
	require.Equal(t, "ukrgx", out.Asset)
	require.Equal(t, "1000000000000000000", out.Amount)
	require.Equal(t, "test-402", out.Extra["wauthChainId"])
	require.Equal(t, cevm.PriceDecimals, out.Extra["decimals"])
}

func TestExactCevmScheme_ValidatePaymentRequirements(t *testing.T) {
	registerTestNetwork(t)
	s := NewExactCevmScheme()

	raw := make([]byte, 20)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	payTo, err := cevm.EncodeBech32Address("cosmos", raw)
	require.NoError(t, err)

	err = s.ValidatePaymentRequirements(x402.PaymentRequirements{
		Network: testNetwork,
		Scheme:  cevm.SchemeExact,
		PayTo:   payTo,
		Amount:  "1000",
		Asset:   "ukrgx",
	})
	require.NoError(t, err)

	err = s.ValidatePaymentRequirements(x402.PaymentRequirements{
		Network: "eip155:1",
		Scheme:  cevm.SchemeExact,
		PayTo:   payTo,
		Amount:  "1",
	})
	require.Error(t, err)
}

func TestExactCevmScheme_GetSupportedNetworks_includesRegistered(t *testing.T) {
	registerTestNetwork(t)
	s := NewExactCevmScheme()
	list := s.GetSupportedNetworks()
	var found bool
	for _, n := range list {
		if n == testNetwork {
			found = true
			break
		}
	}
	require.True(t, found)
}
