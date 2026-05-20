package cevm

import (
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	wauthtypes "github.com/cosmos/evm/x/wauth/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestSignWauthAuthorization_roundTrip(t *testing.T) {
	priv, err := crypto.GenerateKey()
	require.NoError(t, err)

	from := sdk.AccAddress(crypto.PubkeyToAddress(priv.PublicKey).Bytes())
	to := sdk.AccAddress([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20})

	coins, err := sdk.ParseCoinsNormalized("1000atest")
	require.NoError(t, err)

	var nonceBytes [32]byte
	copy(nonceBytes[:], []byte("0123456789abcdef0123456789abcdef"))
	nonce, err := wauthtypes.NonceFromBytes(nonceBytes[:])
	require.NoError(t, err)

	now := time.Now().UTC().Truncate(time.Second)
	auth := wauthtypes.NewAuthorization(
		from,
		to,
		coins,
		nonce,
		now.Add(-30*time.Second),
		now.Add(time.Hour),
		"test-chain",
		"",
	)

	sig, err := SignWauthAuthorization(priv, auth)
	require.NoError(t, err)
	require.Len(t, sig, 64)

	ok, err := VerifyWauthAuthorizationSignature(auth, sig, priv)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestCosmosAuthorizationToWauth_roundTripJSONFields(t *testing.T) {
	priv, err := crypto.GenerateKey()
	require.NoError(t, err)

	from := sdk.AccAddress(crypto.PubkeyToAddress(priv.PublicKey).Bytes())
	to2 := sdk.AccAddress([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 21})

	coins, err := sdk.ParseCoinsNormalized("1000atest")
	require.NoError(t, err)

	var nonceBytes [32]byte
	copy(nonceBytes[:], []byte("fedcba9876543210fedcba9876543210"))
	nonce, err := wauthtypes.NonceFromBytes(nonceBytes[:])
	require.NoError(t, err)

	now := time.Now().UTC().Truncate(time.Second)
	auth := wauthtypes.NewAuthorization(
		from,
		to2,
		coins,
		nonce,
		now,
		now.Add(10*time.Minute),
		"9001",
		"memo-on-tx",
	)

	jsonAuth := WauthToCosmosAuthorization(auth)
	wauthBack, err := CosmosAuthorizationToWauth(&jsonAuth)
	require.NoError(t, err)
	require.Equal(t, auth.From, wauthBack.From)
	require.Equal(t, auth.To, wauthBack.To)
	require.True(t, auth.Coins.Equal(wauthBack.Coins))
	require.Equal(t, auth.ChainId, wauthBack.ChainId)
	require.Equal(t, auth.Memo, wauthBack.Memo)
}
