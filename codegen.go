package main

import (
	"crypto/rand"
	"math/big"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// to generate a 6 digit code
func NewCode() (string, error) {
	code := ""
	max := big.NewInt(62)

	for range 6 {
		random, err := rand.Int(rand.Reader, max)

		if err != nil {
			return "", err
		}

		code += string(alphabet[random.Int64()])
	}

	return code, nil
}
