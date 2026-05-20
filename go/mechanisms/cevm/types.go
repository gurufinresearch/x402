package cevm

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// CosmosAuthorization is the JSON-friendly x402 payload view of wauth Authorization.
// Field names match facilitator/internal/types and on-chain wauth JSON conventions.
type CosmosAuthorization struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Coins       string `json:"coins"`
	Nonce       string `json:"nonce"`
	ValidAfter  string `json:"valid_after,omitempty"`
	ValidBefore string `json:"valid_before"`
	ChainId     string `json:"chain_id"`
	Memo        string `json:"memo,omitempty"`
}

// ExactCosmosPayload is the inner v2 payload (maps to PaymentPayload.Payload).
type ExactCosmosPayload struct {
	Signature     string              `json:"signature,omitempty"`
	Authorization CosmosAuthorization `json:"authorization"`
}

// ToMap builds the payload map for types.PaymentPayload.Payload.
func (p *ExactCosmosPayload) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"authorization": authorizationToMap(p.Authorization),
	}
	if p.Signature != "" {
		m["signature"] = p.Signature
	}
	return m
}

func authorizationToMap(a CosmosAuthorization) map[string]interface{} {
	out := map[string]interface{}{
		"from":         a.From,
		"to":           a.To,
		"coins":        a.Coins,
		"nonce":        a.Nonce,
		"valid_before": a.ValidBefore,
		"chain_id":     a.ChainId,
	}
	if a.ValidAfter != "" {
		out["valid_after"] = a.ValidAfter
	}
	if a.Memo != "" {
		out["memo"] = a.Memo
	}
	return out
}

// CosmosPayloadFromMap parses the inner payload map.
func CosmosPayloadFromMap(data map[string]interface{}) (*ExactCosmosPayload, error) {
	auth, err := ExtractCosmosAuthorization(data)
	if err != nil {
		return nil, err
	}
	p := &ExactCosmosPayload{Authorization: *auth}
	if sig, ok := data["signature"].(string); ok {
		p.Signature = sig
	}
	return p, nil
}

// ExtractCosmosAuthorization extracts CosmosAuthorization from a payload map.
func ExtractCosmosAuthorization(payload map[string]interface{}) (*CosmosAuthorization, error) {
	authRaw, ok := payload["authorization"]
	if !ok {
		return nil, fmt.Errorf("payload missing 'authorization' field")
	}
	authBytes, err := json.Marshal(authRaw)
	if err != nil {
		return nil, fmt.Errorf("marshal authorization: %w", err)
	}
	var auth CosmosAuthorization
	if err := json.Unmarshal(authBytes, &auth); err != nil {
		return nil, fmt.Errorf("unmarshal cosmos authorization: %w", err)
	}
	return &auth, nil
}

// ExtractCosmosSignature extracts the sender signature bytes from a payload map (hex string).
func ExtractCosmosSignature(payload map[string]interface{}) ([]byte, error) {
	sigRaw, ok := payload["signature"]
	if !ok {
		return nil, fmt.Errorf("payload missing 'signature' field")
	}
	sigHex, ok := sigRaw.(string)
	if !ok {
		return nil, fmt.Errorf("signature is not a string")
	}
	sigHex = strings.TrimPrefix(sigHex, "0x")
	sigHex = strings.TrimPrefix(sigHex, "0X")
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return nil, fmt.Errorf("invalid signature hex: %w", err)
	}
	if len(sig) != 64 && len(sig) != 65 {
		return nil, fmt.Errorf("signature must be 64 or 65 bytes, got %d", len(sig))
	}
	return sig, nil
}
