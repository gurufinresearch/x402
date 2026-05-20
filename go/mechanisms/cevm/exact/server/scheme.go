package server

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	x402 "github.com/gurufinresearch/x402/go"
	"github.com/gurufinresearch/x402/go/mechanisms/cevm"
	"github.com/gurufinresearch/x402/go/types"
)

// ExactCevmScheme implements [x402.SchemeNetworkServer] for Cosmos/EVM wauth exact payments (V2).
type ExactCevmScheme struct {
	moneyParsers []x402.MoneyParser
}

// NewExactCevmScheme creates a new ExactCevmScheme.
func NewExactCevmScheme() *ExactCevmScheme {
	return &ExactCevmScheme{
		moneyParsers: []x402.MoneyParser{},
	}
}

// Scheme returns the scheme identifier.
func (s *ExactCevmScheme) Scheme() string {
	return cevm.SchemeExact
}

// RegisterMoneyParser registers a custom money parser in the parser chain.
func (s *ExactCevmScheme) RegisterMoneyParser(parser x402.MoneyParser) *ExactCevmScheme {
	s.moneyParsers = append(s.moneyParsers, parser)
	return s
}

// ParsePrice parses a price and converts it to an asset amount (V2).
// For Cosmos EVM networks, [x402.AssetAmount.Asset] holds the token denom (e.g. "ukrgx").
// Amounts use a fixed [cevm.PriceDecimals] scale: 10^18 smallest units = one whole unit (USD, KRW, etc.).
func (s *ExactCevmScheme) ParsePrice(price x402.Price, network x402.Network) (x402.AssetAmount, error) {
	networkStr := string(network)

	if _, _, err := cevm.ParseCosmosEVMNetwork(networkStr); err != nil {
		return x402.AssetAmount{}, fmt.Errorf("%s: %w", ErrUnsupportedNetwork, err)
	}

	if priceMap, ok := price.(map[string]interface{}); ok {
		if amountVal, hasAmount := priceMap["amount"]; hasAmount {
			amountStr, ok := amountVal.(string)
			if !ok {
				return x402.AssetAmount{}, errors.New(ErrAmountMustBeString)
			}

			asset := ""
			if assetVal, hasAsset := priceMap["asset"]; hasAsset {
				if assetStr, ok := assetVal.(string); ok {
					asset = assetStr
				}
			}

			if asset == "" {
				return x402.AssetAmount{}, errors.New(ErrDenomRequired)
			}

			extra := make(map[string]interface{})
			if extraVal, hasExtra := priceMap["extra"]; hasExtra {
				if extraMap, ok := extraVal.(map[string]interface{}); ok {
					for k, v := range extraMap {
						extra[k] = v
					}
				}
			}
			if _, ok := extra["decimals"]; !ok {
				extra["decimals"] = cevm.PriceDecimals
			}

			return x402.AssetAmount{
				Amount: amountStr,
				Asset:  asset,
				Extra:  extra,
			}, nil
		}
	}

	decimalAmount, err := s.parseMoneyToDecimal(price)
	if err != nil {
		return x402.AssetAmount{}, err
	}

	for _, parser := range s.moneyParsers {
		result, err := parser(decimalAmount, network)
		if err != nil {
			continue
		}
		if result != nil {
			return *result, nil
		}
	}

	return s.defaultMoneyConversion(decimalAmount, networkStr)
}

func (s *ExactCevmScheme) parseMoneyToDecimal(price x402.Price) (float64, error) {
	switch v := price.(type) {
	case string:
		cleanPrice := strings.TrimSpace(v)
		cleanPrice = strings.TrimPrefix(cleanPrice, "$")
		cleanPrice = strings.TrimPrefix(cleanPrice, "₩")
		cleanPrice = strings.TrimSuffix(cleanPrice, " TEST")
		cleanPrice = strings.TrimSuffix(cleanPrice, " USD")
		cleanPrice = strings.TrimSuffix(cleanPrice, " USGX")
		cleanPrice = strings.TrimSuffix(cleanPrice, " KRW")
		cleanPrice = strings.TrimSuffix(cleanPrice, " KRGX")
		cleanPrice = strings.TrimSpace(cleanPrice)

		amount, err := strconv.ParseFloat(cleanPrice, 64)
		if err != nil {
			return 0, fmt.Errorf("%s: '%s': %w", ErrFailedToParsePrice, v, err)
		}
		return amount, nil

	case float64:
		return v, nil

	case int:
		return float64(v), nil

	case int64:
		return float64(v), nil

	default:
		return 0, fmt.Errorf("%s: %T", ErrUnsupportedPriceType, price)
	}
}

func (s *ExactCevmScheme) defaultMoneyConversion(amount float64, network string) (x402.AssetAmount, error) {
	config, err := cevm.GetNetworkConfig(network)
	if err != nil {
		return x402.AssetAmount{}, err
	}

	if config.DefaultAsset.Denom == "" {
		return x402.AssetAmount{}, fmt.Errorf("%s: %s", ErrDefaultDenomUnset, network)
	}

	decimals := cevm.PriceDecimals

	oneUnit := float64(1)
	for i := 0; i < decimals; i++ {
		oneUnit *= 10
	}

	if amount >= oneUnit && amount == float64(int64(amount)) {
		return x402.AssetAmount{
			Asset:  config.DefaultAsset.Denom,
			Amount: fmt.Sprintf("%.0f", amount),
			Extra:  s.defaultExtra(config),
		}, nil
	}

	amountStr := fmt.Sprintf("%.*f", decimals, amount)
	parsedAmount, err := cevm.ParseAmount(amountStr, decimals)
	if err != nil {
		return x402.AssetAmount{}, fmt.Errorf("%s: %w", ErrFailedToConvertAmount, err)
	}

	return x402.AssetAmount{
		Asset:  config.DefaultAsset.Denom,
		Amount: parsedAmount.String(),
		Extra:  s.defaultExtra(config),
	}, nil
}

func (s *ExactCevmScheme) defaultExtra(config *cevm.NetworkConfig) map[string]interface{} {
	extra := map[string]interface{}{
		"decimals": cevm.PriceDecimals,
	}
	if config.DefaultAsset.Name != "" {
		extra["name"] = config.DefaultAsset.Name
	}
	if cid := strings.TrimSpace(config.WauthChainID); cid != "" {
		extra["wauthChainId"] = cid
	}
	return extra
}

// EnhancePaymentRequirements adds scheme-specific fields for wauth clients.
func (s *ExactCevmScheme) EnhancePaymentRequirements(
	ctx context.Context,
	requirements types.PaymentRequirements,
	supportedKind types.SupportedKind,
	extensionKeys []string,
) (types.PaymentRequirements, error) {
	_ = ctx

	networkStr := string(requirements.Network)
	if _, _, err := cevm.ParseCosmosEVMNetwork(networkStr); err != nil {
		return requirements, fmt.Errorf("%s: %w", ErrUnsupportedNetwork, err)
	}

	config, err := cevm.GetNetworkConfig(networkStr)
	if err != nil {
		return requirements, err
	}

	if requirements.Asset == "" {
		requirements.Asset = config.DefaultAsset.Denom
	}

	if requirements.Amount != "" && strings.Contains(requirements.Amount, ".") {
		decimals := cevm.PriceDecimals
		amount, err := cevm.ParseAmount(requirements.Amount, decimals)
		if err != nil {
			return requirements, fmt.Errorf("%s: %w", ErrFailedToParseAmount, err)
		}
		requirements.Amount = amount.String()
	}

	if requirements.Extra == nil {
		requirements.Extra = make(map[string]interface{})
	}

	if _, ok := requirements.Extra["wauthChainId"]; !ok {
		if cid := strings.TrimSpace(config.WauthChainID); cid != "" {
			requirements.Extra["wauthChainId"] = cid
		} else if suffix, err := cevmWauthSuffix(networkStr); err == nil {
			requirements.Extra["wauthChainId"] = suffix
		}
	}

	if config.DefaultAsset.Name != "" {
		if _, ok := requirements.Extra["name"]; !ok {
			requirements.Extra["name"] = config.DefaultAsset.Name
		}
	}
	if _, ok := requirements.Extra["decimals"]; !ok {
		requirements.Extra["decimals"] = cevm.PriceDecimals
	}

	if supportedKind.Extra != nil {
		for _, key := range extensionKeys {
			if val, ok := supportedKind.Extra[key]; ok {
				requirements.Extra[key] = val
			}
		}
	}

	return requirements, nil
}

func cevmWauthSuffix(network string) (string, error) {
	_, suffix, err := cevm.ParseCosmosEVMNetwork(network)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(suffix) == "" {
		return "", fmt.Errorf("empty cevm network suffix")
	}
	return suffix, nil
}

// GetDisplayAmount formats an amount in smallest units for display.
// denom is optional context (e.g. requirements.Asset); when empty the configured default denom label is used.
func (s *ExactCevmScheme) GetDisplayAmount(amount string, network string, denom string) (string, error) {
	config, err := cevm.GetNetworkConfig(network)
	if err != nil {
		return "", err
	}

	amountBig, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return "", fmt.Errorf("invalid amount: %s", amount)
	}

	formatted := cevm.FormatAmount(amountBig, cevm.PriceDecimals)
	label := strings.TrimSpace(denom)
	if label == "" {
		label = config.DefaultAsset.Denom
	}
	if config.DefaultAsset.Name != "" {
		label = config.DefaultAsset.Name
	}
	return formatted + " " + label, nil
}

// ValidatePaymentRequirements validates payment requirements for this scheme.
func (s *ExactCevmScheme) ValidatePaymentRequirements(requirements x402.PaymentRequirements) error {
	networkStr := string(requirements.Network)
	if _, _, err := cevm.ParseCosmosEVMNetwork(networkStr); err != nil {
		return fmt.Errorf("%s: %w", ErrUnsupportedNetwork, err)
	}

	if !cevm.IsValidBech32Account(requirements.PayTo) {
		return fmt.Errorf("%s: %s", ErrInvalidPayToAddress, requirements.PayTo)
	}

	if requirements.Amount == "" {
		return errors.New(ErrAmountRequired)
	}

	amount, ok := new(big.Int).SetString(requirements.Amount, 10)
	if !ok || amount.Sign() <= 0 {
		return fmt.Errorf("%s: %s", ErrInvalidAmount, requirements.Amount)
	}

	if requirements.Asset != "" {
		if strings.TrimSpace(requirements.Asset) == "" {
			return fmt.Errorf("%s: %s", ErrInvalidDenom, requirements.Asset)
		}
	}

	return nil
}

// ConvertToTokenAmount converts a decimal human amount to smallest price units ([cevm.PriceDecimals] per whole unit).
func (s *ExactCevmScheme) ConvertToTokenAmount(decimalAmount string, network string) (string, error) {
	_, err := cevm.GetNetworkConfig(network)
	if err != nil {
		return "", err
	}

	amount, err := cevm.ParseAmount(decimalAmount, cevm.PriceDecimals)
	if err != nil {
		return "", err
	}
	return amount.String(), nil
}

// ConvertFromTokenAmount converts smallest price units to a decimal string ([cevm.PriceDecimals] scale).
func (s *ExactCevmScheme) ConvertFromTokenAmount(tokenAmount string, network string) (string, error) {
	_, err := cevm.GetNetworkConfig(network)
	if err != nil {
		return "", err
	}

	amount, ok := new(big.Int).SetString(tokenAmount, 10)
	if !ok {
		return "", fmt.Errorf("%s: %s", ErrInvalidTokenAmount, tokenAmount)
	}

	return cevm.FormatAmount(amount, cevm.PriceDecimals), nil
}

// GetSupportedNetworks returns configured cevm CAIP-2 networks.
func (s *ExactCevmScheme) GetSupportedNetworks() []string {
	return cevm.ListConfiguredNetworks()
}
