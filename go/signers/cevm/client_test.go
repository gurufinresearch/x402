package cevm

import (
	"context"
	"strings"
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	wauthtypes "github.com/cosmos/evm/x/wauth/types"
	"github.com/ethereum/go-ethereum/crypto"

	x402cevm "github.com/gurufinresearch/x402/go/mechanisms/cevm"
)

// Same deterministic test key as [github.com/gurufinresearch/x402/go/signers/evm].
const testPrivateKeyHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestNewClientSignerFromPrivateKey(t *testing.T) {
	wantEth := "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
	priv, err := crypto.HexToECDSA(testPrivateKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	wantBech32, err := x402cevm.EncodeBech32Address("cosmos", crypto.PubkeyToAddress(priv.PublicKey).Bytes())
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		key        string
		hrp        string
		wantErr    bool
		wantBech32 string
		wantEth    string
	}{
		{
			name:       "valid key with 0x prefix",
			key:        "0x" + testPrivateKeyHex,
			hrp:        "cosmos",
			wantErr:    false,
			wantBech32: wantBech32,
			wantEth:    wantEth,
		},
		{
			name:       "valid key without 0x prefix",
			key:        testPrivateKeyHex,
			hrp:        "cosmos",
			wantErr:    false,
			wantBech32: wantBech32,
			wantEth:    wantEth,
		},
		{
			name:    "invalid key",
			key:     "not-hex",
			hrp:     "cosmos",
			wantErr: true,
		},
		{
			name:    "empty bech32 prefix",
			key:     testPrivateKeyHex,
			hrp:     "",
			wantErr: true,
		},
		{
			name:    "whitespace-only bech32 prefix",
			key:     testPrivateKeyHex,
			hrp:     "   ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signer, err := NewClientSignerFromPrivateKey(tt.key, tt.hrp)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewClientSignerFromPrivateKey() err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if tt.wantBech32 != "" && signer.Bech32Address() != tt.wantBech32 {
				t.Errorf("Bech32Address() = %q, want %q", signer.Bech32Address(), tt.wantBech32)
			}
			if tt.wantEth != "" && !equalAddresses(signer.EthereumAddress(), tt.wantEth) {
				t.Errorf("EthereumAddress() = %q, want %q", signer.EthereumAddress(), tt.wantEth)
			}
		})
	}
}

func TestNewClientSignerFromPrivateKeyAsInterface(t *testing.T) {
	s, err := NewClientSignerFromPrivateKeyAsInterface("0x"+testPrivateKeyHex, "cosmos")
	if err != nil {
		t.Fatal(err)
	}
	if s.Bech32Address() == "" {
		t.Fatal("expected non-empty Bech32Address")
	}
}

func TestClientSigner_SignWauthAuthorization(t *testing.T) {
	signer, err := NewClientSignerFromPrivateKey(testPrivateKeyHex, "cosmos")
	if err != nil {
		t.Fatal(err)
	}

	priv, err := crypto.HexToECDSA(testPrivateKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	from := sdk.AccAddress(crypto.PubkeyToAddress(priv.PublicKey).Bytes())
	to := sdk.AccAddress([]byte{9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10})

	coins, err := sdk.ParseCoinsNormalized("1000atest")
	if err != nil {
		t.Fatal(err)
	}
	var nb [32]byte
	copy(nb[:], []byte("abcdef0123456789abcdef0123456789"))
	nonce, err := wauthtypes.NonceFromBytes(nb[:])
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	auth := wauthtypes.NewAuthorization(from, to, coins, nonce, now, now.Add(10*time.Minute), "test-chain", "")

	sig, err := signer.SignWauthAuthorization(context.Background(), auth)
	if err != nil {
		t.Fatalf("SignWauthAuthorization: %v", err)
	}
	if len(sig) != 64 {
		t.Fatalf("want 64-byte compact sig, got %d", len(sig))
	}
	ok, err := x402cevm.VerifyWauthAuthorizationSignature(auth, sig, priv)
	if err != nil || !ok {
		t.Fatalf("VerifyWauthAuthorizationSignature ok=%v err=%v", ok, err)
	}
}

func equalAddresses(a, b string) bool {
	return strings.EqualFold(strings.TrimPrefix(strings.ToLower(a), "0x"), strings.TrimPrefix(strings.ToLower(b), "0x"))
}
