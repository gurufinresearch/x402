package server

import (
	"fmt"
	"testing"

	x402 "github.com/gurufinresearch/x402/go"

	"github.com/stretchr/testify/require"
)

func TestRegisterMoneyParser_Cevm(t *testing.T) {
	registerTestNetwork(t)
	s := NewExactCevmScheme()

	s.RegisterMoneyParser(func(amount float64, network x402.Network) (*x402.AssetAmount, error) {
		if amount > 100 {
			return &x402.AssetAmount{
				Amount: fmt.Sprintf("%.0f", amount*1e6),
				Asset:  "ubig",
				Extra:  map[string]interface{}{"tier": "large"},
			}, nil
		}
		return nil, nil
	})

	got, err := s.ParsePrice(200.0, testNetwork)
	require.NoError(t, err)
	require.Equal(t, "ubig", got.Asset)
	require.Equal(t, "200000000", got.Amount)
	require.Equal(t, "large", got.Extra["tier"])

	got2, err := s.ParsePrice(50.0, testNetwork)
	require.NoError(t, err)
	require.Equal(t, "ukrgx", got2.Asset)
	require.Equal(t, "50000000000000000000", got2.Amount)
}
