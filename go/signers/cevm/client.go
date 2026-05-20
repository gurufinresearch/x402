package cevm

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"

	x402cevm "github.com/gurufinresearch/x402/go/mechanisms/cevm"
)

// ClientSigner implements [x402cevm.ClientCevmSigner] for Cosmos/EVM wauth payments.
// It wraps the mechanism signer so callers can depend on github.com/.../signers/cevm
// alongside [github.com/gurufinresearch/x402/go/signers/evm] for EVM EIP-712 flows.
type ClientSigner struct {
	*x402cevm.ClientSigner
}

// NewClientSignerFromPrivateKey creates a signer from a hex-encoded secp256k1 private key
// and the chain account bech32 HRP (e.g. "cosmos", "guru").
//
// The same key material is used as on Ethereum; only the address encoding differs.
func NewClientSignerFromPrivateKey(privateKeyHex, bech32AccountPrefix string) (*ClientSigner, error) {
	privateKeyHex = strings.TrimSpace(privateKeyHex)
	bech32AccountPrefix = strings.TrimSpace(bech32AccountPrefix)
	if bech32AccountPrefix == "" {
		return nil, fmt.Errorf("bech32AccountPrefix must not be empty")
	}
	inner, err := x402cevm.NewClientSignerFromPrivateKey(privateKeyHex, bech32AccountPrefix)
	if err != nil {
		return nil, err
	}
	return &ClientSigner{ClientSigner: inner}, nil
}

// NewClientSignerFromPrivateKeyAsInterface is like [NewClientSignerFromPrivateKey] but returns the mechanism interface.
func NewClientSignerFromPrivateKeyAsInterface(privateKeyHex, bech32AccountPrefix string) (x402cevm.ClientCevmSigner, error) {
	return NewClientSignerFromPrivateKey(privateKeyHex, bech32AccountPrefix)
}

// EthereumAddress returns the EIP-155-style 0x-prefixed address for the same key (optional debugging / bridging).
func (s *ClientSigner) EthereumAddress() string {
	return crypto.PubkeyToAddress(s.ECDSAPrivateKey().PublicKey).Hex()
}

var _ x402cevm.ClientCevmSigner = (*ClientSigner)(nil)
