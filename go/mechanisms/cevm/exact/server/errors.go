package server

// Server error constants for the exact Cosmos/EVM (wauth) scheme (V2).
const (
	ErrAmountMustBeString    = "invalid_exact_cevm_server_amount_must_be_string"
	ErrDenomRequired         = "invalid_exact_cevm_server_denom_required"
	ErrFailedToParsePrice    = "invalid_exact_cevm_server_failed_to_parse_price"
	ErrUnsupportedPriceType  = "invalid_exact_cevm_server_unsupported_price_type"
	ErrFailedToConvertAmount = "invalid_exact_cevm_server_failed_to_convert_amount"
	ErrNoNetworkConfig       = "invalid_exact_cevm_server_no_network_config"
	ErrDefaultDenomUnset     = "invalid_exact_cevm_server_default_denom_unset"
	ErrFailedToParseAmount   = "invalid_exact_cevm_server_failed_to_parse_amount"
	ErrInvalidPayToAddress   = "invalid_exact_cevm_server_invalid_payto_address"
	ErrAmountRequired        = "invalid_exact_cevm_server_amount_required"
	ErrInvalidAmount         = "invalid_exact_cevm_server_invalid_amount"
	ErrInvalidDenom          = "invalid_exact_cevm_server_invalid_denom"
	ErrInvalidTokenAmount    = "invalid_exact_cevm_server_invalid_token_amount"
	ErrUnsupportedNetwork    = "invalid_exact_cevm_server_unsupported_network"
)
