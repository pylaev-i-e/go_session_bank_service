package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func ComparePassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func HashCVV(cvv string) (string, error) {
	return HashPassword(cvv)
}

func PGPEncrypt(plain, key string) string {
	raw := key + ":" + plain
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

func PGPDecrypt(cipher string) (string, bool) {
	raw, err := base64.StdEncoding.DecodeString(cipher)
	if err != nil {
		return "", false
	}
	s := string(raw)
	i := -1
	for idx, ch := range s {
		if ch == ':' {
			i = idx
			break
		}
	}
	if i <= 0 || i+1 >= len(s) {
		return "", false
	}
	return s[i+1:], true
}

func HMACSHA256(value, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(value))
	return hex.EncodeToString(m.Sum(nil))
}

func VerifyHMAC(value, secret, expected string) bool {
	actual := HMACSHA256(value, secret)
	return hmac.Equal([]byte(actual), []byte(expected))
}
