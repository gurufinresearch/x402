package cevm

import (
	"fmt"
	"sort"
)

// AssetInfo describes the default fee/token denom for a Cosmos EVM (wauth) network.
// Asset is identified by denom string (not a contract address).
type AssetInfo struct {
	Denom string
	// Decimals is reserved for on-chain denom metadata; x402 price amounts for cevm
	// always use [PriceDecimals] (1e18 per whole unit). Server pricing ignores this field.
	Decimals int
	Name     string
}

// NetworkConfig holds per-CAIP-2 defaults for cevm:* networks.
type NetworkConfig struct {
	DefaultAsset AssetInfo
	// WauthChainID is the value clients must put in Authorization.chain_id when it
	// differs from the CAIP-2 suffix. Empty means use the suffix after "cevm:".
	WauthChainID string
}

// NetworkConfigs maps CAIP-2 network id (e.g. "cevm:9001") to defaults.
// Register entries before using [server.ExactCevmScheme] money parsing or enhancement.
var NetworkConfigs = map[string]NetworkConfig{}

// GetNetworkConfig returns configuration for a cevm CAIP-2 network.
func GetNetworkConfig(network string) (*NetworkConfig, error) {
	if _, _, err := ParseCosmosEVMNetwork(network); err != nil {
		return nil, err
	}
	cfg, ok := NetworkConfigs[network]
	if !ok {
		return nil, fmt.Errorf("no network configuration for %q: register NetworkConfigs[%q]", network, network)
	}
	c := cfg
	return &c, nil
}

// ListConfiguredNetworks returns sorted CAIP-2 ids present in [NetworkConfigs].
func ListConfiguredNetworks() []string {
	out := make([]string, 0, len(NetworkConfigs))
	for k := range NetworkConfigs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// IsValidBech32Account reports whether addr decodes to a 20-byte account (eth-style cevm account).
func IsValidBech32Account(addr string) bool {
	b, err := DecodeBech32Address(addr)
	return err == nil && len(b) == 20
}
