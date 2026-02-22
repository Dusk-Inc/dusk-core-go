package functions

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"
)

type HexOptions struct {
	Label          string
	ExpectedLength *int
}

func ToUTF8(value string) []byte {
	return []byte(value)
}

func FromUTF8(bytes []byte) string {
	return string(bytes)
}

func ToHex(bytes []byte) string {
	return hex.EncodeToString(bytes)
}

func FromHex(value string, options HexOptions) ([]byte, error) {
	label := options.Label
	if label == "" {
		label = "value"
	}

	normalized := strings.TrimSpace(value)
	if normalized == "" || len(normalized)%2 != 0 || !tokens.RegexHexEvenLength.MatchString(normalized) {
		return nil, fmt.Errorf("%s is not valid hex.", label)
	}

	if options.ExpectedLength != nil && len(normalized) != *options.ExpectedLength {
		return nil, fmt.Errorf("%s must be %d hex characters.", label, *options.ExpectedLength)
	}

	decoded, decodeError := hex.DecodeString(normalized)
	if decodeError != nil {
		return nil, fmt.Errorf("%s is not valid hex.", label)
	}
	return decoded, nil
}

func ToBase64(bytes []byte) string {
	return base64.StdEncoding.EncodeToString(bytes)
}

func FromBase64(value string) ([]byte, error) {
	decoded, decodeError := base64.StdEncoding.DecodeString(value)
	if decodeError != nil {
		return nil, decodeError
	}
	return decoded, nil
}

func ToBase64URL(value string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func FromBase64URL(value string) (string, error) {
	decoded, decodeError := base64.RawURLEncoding.DecodeString(value)
	if decodeError != nil {
		return "", decodeError
	}
	return string(decoded), nil
}

func ConcatBytes(first []byte, second []byte) []byte {
	combined := make([]byte, 0, len(first)+len(second))
	combined = append(combined, first...)
	combined = append(combined, second...)
	return combined
}

func CloneBytes(bytes []byte) []byte {
	if bytes == nil {
		return nil
	}

	copyBuffer := make([]byte, len(bytes))
	copy(copyBuffer, bytes)
	return copyBuffer
}
