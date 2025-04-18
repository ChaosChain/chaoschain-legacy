package types

import "encoding/binary"

var _ binary.ByteOrder

const (
	// ChaosStorageSlotKeyPrefix is the prefix to retrieve all ChaosStorageSlot
	ChaosStorageSlotKeyPrefix = "ChaosStorageSlot/value/"
)

// ChaosStorageSlotKey returns the store key to retrieve a ChaosStorageSlot from the index fields
func ChaosStorageSlotKey(
	storageKey string,
) []byte {
	var key []byte

	keyBytes := []byte(storageKey)
	key = append(key, keyBytes...)
	key = append(key, []byte("/")...)

	return key
}
