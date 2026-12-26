package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// Without 0, O, 1, I and L, which are misread when a code is copied by hand.
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

const codeLength = 8

// NewToken returns a long-lived secret and the hash to keep in its place.
func NewToken() (token string, hash []byte) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, HashToken(token)
}

// The secrets hashed here are random and long, so a plain digest is enough: there is nothing to guess.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func newCode() string {
	raw := make([]byte, codeLength)
	_, _ = rand.Read(raw)
	code := make([]byte, 0, codeLength+1)
	for i, b := range raw {
		if i == codeLength/2 {
			code = append(code, '-')
		}
		code = append(code, codeAlphabet[int(b)%len(codeAlphabet)])
	}
	return string(code)
}

func hashCode(code string) []byte {
	cleaned := strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' {
			return -1
		}
		return r
	}, strings.ToUpper(code))
	return HashToken(cleaned)
}
