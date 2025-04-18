package types

import "encoding/binary"

var _ binary.ByteOrder

const (
	// UsedSignatureKeyPrefix is the prefix to retrieve all UsedSignature
	UsedSignatureKeyPrefix = "UsedSignature/value/"
)

// UsedSignatureKey returns the store key to retrieve a UsedSignature from the index fields
func UsedSignatureKey(
	signature []byte,
) []byte {
	var key []byte

	key = append(key, signature...)
	key = append(key, []byte("/")...)

	return key
}
