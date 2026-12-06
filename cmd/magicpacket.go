package main

import (
	"encoding/hex"
	"errors"
)

func ExtractMacAddress(source []byte) (string, error) {
	// check nil
	if source == nil {
		return "", errors.New("source is nil")
	}

	// check length (must be 102 bytes)
	if len(source) < 102 {
		return "", errors.New("must be 102 bytes")
	}

	// check first 6 bytes (header)
	fb := source[:6]
	for _, b := range fb {
		if b != 0xff {
			return "", errors.New("header is incorrect")
		}
	}

	macBytes := source[6:12]

	return hex.EncodeToString(macBytes), nil
}
