package types

const (
	// ModuleName defines the module name
	ModuleName = "extval"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_extval"
)

var (
	ParamsKey = []byte("p_extval")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}
