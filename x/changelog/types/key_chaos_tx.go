package types

import "encoding/binary"

var _ binary.ByteOrder

const (
	// ChaosTxKeyPrefix is the prefix to retrieve all ChaosTx
	ChaosTxKeyPrefix = "ChaosTx/value/"
)

// ChaosTxKey returns the store key to retrieve a ChaosTx from the index fields
func ChaosTxKey(
	txid string,
) []byte {
	var key []byte

	txidBytes := []byte(txid)
	key = append(key, txidBytes...)
	key = append(key, []byte("/")...)

	return key
}
