package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

type UUID [16]byte

func ParseUUID(text string) (UUID, bool) {
	var id UUID
	if len(text) != 36 || text[8] != '-' || text[13] != '-' || text[18] != '-' || text[23] != '-' {
		return id, false
	}
	var raw [32]byte
	offset := copy(raw[:], text[:8])
	offset += copy(raw[offset:], text[9:13])
	offset += copy(raw[offset:], text[14:18])
	offset += copy(raw[offset:], text[19:23])
	copy(raw[offset:], text[24:])
	_, err := hex.Decode(id[:], raw[:])
	return id, err == nil
}

func (id UUID) String() string {
	var result [36]byte
	hex.Encode(result[:8], id[:4])
	hex.Encode(result[9:13], id[4:6])
	hex.Encode(result[14:18], id[6:8])
	hex.Encode(result[19:23], id[8:10])
	hex.Encode(result[24:], id[10:])
	result[8], result[13], result[18], result[23] = '-', '-', '-', '-'
	return string(result[:])
}

type Account struct {
	Email string
	ID    UUID
}

// IDKey compares VLESS authentication identities without retaining credentials.
type IDKey [sha256.Size]byte

func (id UUID) Key() IDKey {
	// Xray blanks these bytes for lookup and deletion.
	id[6], id[7] = 0, 0
	return sha256.Sum256(id[:])
}

func NameKey(email string) string { return strings.ToLower(email) }

// Key separates the native authentication index from the requested settings.
type Key struct {
	Identity IDKey
	Version  IDKey
}
