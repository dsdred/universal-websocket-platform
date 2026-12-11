// Package operatorsecurity owns Control Plane authentication and access policy.
package operatorsecurity

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	maxPasswordBytes = 1024
	verifierPrefix   = "uwp1$argon2id$m=19456,t=2,p=1$"
)

var encoding = base64.RawURLEncoding.Strict()

type verifier struct {
	salt   [16]byte
	digest [32]byte
}

// HashPassword validates and derives a new, salted operator verifier.
func HashPassword(password []byte) (string, error) {
	if !validPassword(password) {
		return "", errors.New("password must be valid UTF-8, at least 15 characters and at most 1024 bytes")
	}
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	digest := argon2.IDKey(password, salt[:], 2, 19456, 1, 32)
	defer clear(digest)
	return verifierPrefix + encoding.EncodeToString(salt[:]) + "$" + encoding.EncodeToString(digest), nil
}

func validPassword(password []byte) bool {
	return len(password) <= maxPasswordBytes && utf8.Valid(password) && utf8.RuneCount(password) >= 15
}

func parseVerifier(raw string) (verifier, error) {
	var result verifier
	fields, ok := strings.CutPrefix(raw, verifierPrefix)
	salt, digest, split := strings.Cut(fields, "$")
	if !ok || !split || len(salt) != 22 || len(digest) != 43 {
		return result, errors.New("invalid or unsupported operator verifier")
	}
	n, err := encoding.Decode(result.salt[:], []byte(salt))
	if err != nil || n != len(result.salt) {
		return result, errors.New("invalid operator verifier salt")
	}
	n, err = encoding.Decode(result.digest[:], []byte(digest))
	if err != nil || n != len(result.digest) {
		return result, errors.New("invalid operator verifier digest")
	}
	return result, nil
}

func (v verifier) matches(password []byte) bool {
	if !validPassword(password) {
		return false
	}
	derived := argon2.IDKey(password, v.salt[:], 2, 19456, 1, 32)
	defer clear(derived)
	return subtle.ConstantTimeCompare(v.digest[:], derived) == 1
}
