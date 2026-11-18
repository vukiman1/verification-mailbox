package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "verification_session"
	sessionDuration   = 12 * time.Hour
)

type sessionManager struct {
	secret string
	now    func() time.Time
}

func newSessionManager(secret string) *sessionManager {
	return &sessionManager{secret: secret, now: time.Now}
}

func (m *sessionManager) create(username string) string {
	expiresAt := m.now().Add(sessionDuration).Unix()
	payload := username + "\n" + strconv.FormatInt(expiresAt, 10)
	encodedPayload := base64.RawURLEncoding.EncodeToString([]byte(payload))

	return encodedPayload + "." + m.sign(encodedPayload)
}

func (m *sessionManager) isValid(token string, expectedUsername string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(m.sign(parts[0])), []byte(parts[1])) {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	values := strings.SplitN(string(payload), "\n", 2)
	if len(values) != 2 || !secureEqual(values[0], expectedUsername) {
		return false
	}
	expiresAt, err := strconv.ParseInt(values[1], 10, 64)
	if err != nil {
		return false
	}

	return m.now().Before(time.Unix(expiresAt, 0))
}

func (m *sessionManager) sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(m.secret))
	_, _ = mac.Write([]byte(payload))

	return hex.EncodeToString(mac.Sum(nil))
}
