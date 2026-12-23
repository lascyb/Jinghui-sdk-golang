package jinghui

import (
	"crypto/sha256"
	"encoding/hex"
)

// Sign 计算 SHA256(clientId:secret) 的小写十六进制。
func Sign(clientID, secret string) string {
	sum := sha256.Sum256([]byte(clientID + ":" + secret))
	return hex.EncodeToString(sum[:])
}
