package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func (h *Handler) sign(sessionID string) string {
	mac := hmac.New(sha256.New, []byte(h.secret))
	mac.Write([]byte(sessionID))
	return sessionID + "." + hex.EncodeToString(mac.Sum(nil))
}

func (h *Handler) unsign(value string) (string, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return "", false
	}
	if h.sign(parts[0]) != value {
		return "", false
	}
	return parts[0], true
}
