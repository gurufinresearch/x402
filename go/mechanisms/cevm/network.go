package cevm

import (
	"fmt"
	"strings"
)

// NetworkNamespaceCosmos is the CAIP-2 namespace for Cosmos-style networks in x402.
const NetworkNamespaceCosmosEVM = "cevm"

// ParseCosmosNetwork splits "cosmos:<chain-id-or-label>" into the namespace and remainder.
// The remainder is often the same string as wauth Authorization.chain_id but not guaranteed.
func ParseCosmosEVMNetwork(network string) (namespace, suffix string, err error) {
	parts := strings.SplitN(network, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid network %q: expected namespace:suffix", network)
	}
	if parts[0] != NetworkNamespaceCosmosEVM {
		return "", "", fmt.Errorf("invalid network %q: expected namespace %q", network, NetworkNamespaceCosmosEVM)
	}
	return parts[0], parts[1], nil
}

// WauthChainIDFromRequirements returns the chain_id string placed inside the wauth Authorization.
//
// Resolution order:
//  1. requirements.Extra["wauthChainId"] (string)
//  2. requirements.Extra["chain_id"] (string)
//  3. CAIP-2 suffix after "cevm:" from requirements.Network
func WauthChainIDFromRequirements(network string, extra map[string]interface{}) (string, error) {
	if extra != nil {
		if v, ok := extra["wauthChainId"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), nil
		}
		if v, ok := extra["chain_id"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), nil
		}
	}
	_, suffix, err := ParseCosmosEVMNetwork(network)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(suffix) == "" {
		return "", fmt.Errorf("empty cevm network suffix")
	}
	return suffix, nil
}
