package cevm

// BIP-173 bech32 encode/decode for cosmos account addresses (20-byte pubkey hash).

import (
	"fmt"
	"strings"
)

const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

var bech32CharMap [256]int8

func init() {
	for i := range bech32CharMap {
		bech32CharMap[i] = -1
	}
	for i, c := range bech32Charset {
		bech32CharMap[c] = int8(i)
	}
}

// DecodeBech32Address decodes a bech32 address and returns the raw address bytes (20 bytes for eth accounts).
func DecodeBech32Address(addr string) ([]byte, error) {
	_, data, err := decodeBech32(addr)
	return data, err
}

// EncodeBech32Address encodes raw address bytes to a bech32 string with the given HRP.
func EncodeBech32Address(hrp string, data []byte) (string, error) {
	fiveBit, err := convertBits(data, 8, 5, true)
	if err != nil {
		return "", fmt.Errorf("converting bits: %w", err)
	}
	return bech32Encode(hrp, fiveBit)
}

// Bech32HRP returns the human-readable part of a valid bech32 address (e.g. "cosmos", "guru").
func Bech32HRP(addr string) (string, error) {
	hrp, _, err := decodeBech32(addr)
	return hrp, err
}

func decodeBech32(addr string) (hrp string, decoded []byte, err error) {
	lower := strings.ToLower(addr)

	sep := strings.LastIndex(lower, "1")
	if sep < 1 || sep+7 > len(lower) {
		return "", nil, fmt.Errorf("invalid bech32 address %q: missing separator", addr)
	}

	hrp = lower[:sep]
	dataStr := lower[sep+1:]

	vals := make([]byte, len(dataStr))
	for i, c := range dataStr {
		if c > 255 || bech32CharMap[c] == -1 {
			return "", nil, fmt.Errorf("invalid character %q in bech32", c)
		}
		vals[i] = byte(bech32CharMap[c])
	}

	if !verifyChecksum(hrp, vals) {
		return "", nil, fmt.Errorf("invalid bech32 checksum in %q", addr)
	}

	payload := vals[:len(vals)-6]
	result, err := convertBits(payload, 5, 8, false)
	if err != nil {
		return "", nil, fmt.Errorf("converting bits: %w", err)
	}
	return hrp, result, nil
}

func bech32Encode(hrp string, data []byte) (string, error) {
	checksum := createChecksum(hrp, data)
	combined := append(data, checksum...)

	var sb strings.Builder
	sb.WriteString(hrp)
	sb.WriteByte('1')
	for _, v := range combined {
		if int(v) >= len(bech32Charset) {
			return "", fmt.Errorf("invalid 5-bit value %d", v)
		}
		sb.WriteByte(bech32Charset[v])
	}
	return sb.String(), nil
}

func convertBits(data []byte, fromBits, toBits uint, pad bool) ([]byte, error) {
	acc, bits := 0, uint(0)
	maxVal := (1 << toBits) - 1
	var result []byte

	for _, b := range data {
		acc = (acc << fromBits) | int(b)
		bits += fromBits
		for bits >= toBits {
			bits -= toBits
			result = append(result, byte((acc>>bits)&maxVal))
		}
	}
	if pad {
		if bits > 0 {
			result = append(result, byte((acc<<(toBits-bits))&maxVal))
		}
	} else if bits >= fromBits || ((acc<<(toBits-bits))&maxVal) != 0 {
		return nil, fmt.Errorf("invalid bech32 bit padding")
	}
	return result, nil
}

var bech32Gen = [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}

func polymod(values []byte) uint32 {
	chk := uint32(1)
	for _, v := range values {
		top := chk >> 25
		chk = (chk&0x1ffffff)<<5 ^ uint32(v)
		for i, g := range bech32Gen {
			if (top>>uint(i))&1 != 0 {
				chk ^= g
			}
		}
	}
	return chk
}

func hrpExpand(hrp string) []byte {
	result := make([]byte, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		result[i] = hrp[i] >> 5
		result[len(hrp)+1+i] = hrp[i] & 31
	}
	return result
}

func verifyChecksum(hrp string, data []byte) bool {
	combined := append(hrpExpand(hrp), data...)
	return polymod(combined) == 1
}

func createChecksum(hrp string, data []byte) []byte {
	values := append(hrpExpand(hrp), data...)
	values = append(values, 0, 0, 0, 0, 0, 0)
	pm := polymod(values) ^ 1
	checksum := make([]byte, 6)
	for i := range checksum {
		checksum[i] = byte((pm >> uint(5*(5-i))) & 31)
	}
	return checksum
}
