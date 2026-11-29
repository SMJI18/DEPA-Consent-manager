package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

func ComputeHash(data, prevHash string) string {
	h := sha256.New()
	h.Write([]byte(data + prevHash))
	return hex.EncodeToString(h.Sum(nil))
}
