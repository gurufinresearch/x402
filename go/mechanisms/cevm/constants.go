package cevm

const (
	// SchemeExact is the x402 scheme id for native wauth transfers (same as EVM "exact").
	SchemeExact = "exact"

	// PriceDecimals is the fixed scale for cevm x402 price and requirement amounts:
	// 10^PriceDecimals smallest units = 1 whole display unit (e.g. 1 USD, 1 KRW).
	PriceDecimals = 18

	// DefaultMaxWauthWindowSec matches typical wauth Params.max_valid_window_seconds.
	DefaultMaxWauthWindowSec = 3600

	// DefaultValidAfterSkew moves valid_after slightly before "now" so chain simulation
	// is not strictly before valid_after when node clock trails the client.
	DefaultValidAfterSkew = 30
)
