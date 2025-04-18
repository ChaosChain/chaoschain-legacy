package types

import "encoding/binary"

var _ binary.ByteOrder

const (
	// ProposalExpireKeyPrefix is the prefix to retrieve all ProposalExpire
	ProposalExpireKeyPrefix = "ProposalExpire/value/"
)

// ProposalExpireKey returns the store key to retrieve a ProposalExpire from the index fields
func ProposalExpireKey(
	block uint64,
) []byte {
	var key []byte

	blockBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(blockBytes, block)
	key = append(key, blockBytes...)
	key = append(key, []byte("/")...)

	return key
}
