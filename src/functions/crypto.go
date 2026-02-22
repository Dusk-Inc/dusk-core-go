package functions

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func RandomDigits(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("digit length must be a positive integer")
	}

	output := make([]byte, length)
	for index := 0; index < length; index += 1 {
		randomValue, readError := rand.Int(rand.Reader, big.NewInt(10))
		if readError != nil {
			return "", readError
		}
		output[index] = byte('0' + randomValue.Int64())
	}

	return string(output), nil
}

func RandomHex(byteLength int) (string, error) {
	if byteLength <= 0 {
		return "", fmt.Errorf("byte length must be a positive integer")
	}

	buffer := make([]byte, byteLength)
	if _, readError := rand.Read(buffer); readError != nil {
		return "", readError
	}
	return ToHex(buffer), nil
}
