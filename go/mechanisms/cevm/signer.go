package cevm

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"

	wauthtypes "github.com/cosmos/evm/x/wauth/types"
)

// ClientCevmSigner signs wauth Authorization digests for Cosmos/EVM (eth_secp256k1) accounts.
type ClientCevmSigner interface {
	// Bech32Address returns the sender account address (same 20-byte key material as Ethereum).
	Bech32Address() string
	// SignWauthAuthorization returns a 64-byte compact ECDSA signature (R||S, low-S).
	SignWauthAuthorization(ctx context.Context, auth wauthtypes.Authorization) ([]byte, error)
}

// ClientSigner is an ECDSA-backed ClientCevmSigner using the chain's account bech32 HRP.
type ClientSigner struct {
	privateKey *ecdsa.PrivateKey
	bech32Addr string
}

// NewClientSignerFromPrivateKey builds a signer from a hex private key and the chain account prefix (e.g. "guru", "cosmos").
func NewClientSignerFromPrivateKey(privateKeyHex, bech32AccountPrefix string) (*ClientSigner, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0X")
	priv, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	ethAddr := crypto.PubkeyToAddress(priv.PublicKey)
	bech32Addr, err := EncodeBech32Address(bech32AccountPrefix, ethAddr.Bytes())
	if err != nil {
		return nil, fmt.Errorf("bech32 address: %w", err)
	}
	return &ClientSigner{
		privateKey: priv,
		bech32Addr: bech32Addr,
	}, nil
}

// Bech32Address returns the account bech32 address for this signer.
func (s *ClientSigner) Bech32Address() string { return s.bech32Addr }

// SignWauthAuthorization implements ClientCevmSigner.
func (s *ClientSigner) SignWauthAuthorization(_ context.Context, auth wauthtypes.Authorization) ([]byte, error) {
	return SignWauthAuthorization(s.privateKey, auth)
}

// ECDSAPrivateKey returns the underlying key (advanced use only).
func (s *ClientSigner) ECDSAPrivateKey() *ecdsa.PrivateKey { return s.privateKey }
