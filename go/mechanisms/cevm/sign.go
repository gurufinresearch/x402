package cevm

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/cosmos/evm/crypto/ethsecp256k1"
	wauthtypes "github.com/cosmos/evm/x/wauth/types"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	dcrecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"github.com/ethereum/go-ethereum/crypto"
)

// SignWauthAuthorization signs the canonical wauth digest for auth using an ECDSA
// private key (same curve as Ethereum / Cosmos EVM eth_secp256k1 accounts).
//
// Signing matches github.com/cosmos/evm/x/wauth/types.AuthorizationSignBytes plus
// Keccak256 and compact ECDSA (low-S normalized), as used by the facilitator and
// test clients.
func SignWauthAuthorization(priv *ecdsa.PrivateKey, auth wauthtypes.Authorization) ([]byte, error) {
	if priv == nil {
		return nil, fmt.Errorf("private key is nil")
	}
	digest, err := wauthtypes.AuthorizationSignBytes(auth)
	if err != nil {
		return nil, fmt.Errorf("authorization sign bytes: %w", err)
	}
	signHash := crypto.Keccak256Hash(digest).Bytes()

	ethPriv := &ethsecp256k1.PrivKey{Key: crypto.FromECDSA(priv)}
	secpPriv := secp256k1.PrivKeyFromBytes(ethPriv.Key)

	sig := dcrecdsa.SignCompact(secpPriv, signHash, false)
	if len(sig) == 65 {
		sig = sig[1:]
	}
	sig = ethsecp256k1.NormalizeCompactSignature(sig)
	return sig, nil
}

// VerifyWauthAuthorizationSignature checks sig against auth using the public key
// that will be registered for the sender account (eth_secp256k1).
func VerifyWauthAuthorizationSignature(
	auth wauthtypes.Authorization,
	sig []byte,
	priv *ecdsa.PrivateKey,
) (bool, error) {
	if priv == nil {
		return false, fmt.Errorf("private key is nil")
	}
	ethPriv := &ethsecp256k1.PrivKey{Key: crypto.FromECDSA(priv)}
	return wauthtypes.VerifyAuthorizationSignature(auth, sig, ethPriv.PubKey())
}
