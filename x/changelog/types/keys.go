package types

const (
	// ModuleName defines the module name
	ModuleName = "changelog"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_changelog"
)

var (
	ParamsKey = []byte("p_changelog")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

const (
	ProposalKey      = "Proposal/value/"
	ProposalCountKey = "Proposal/count/"
)

const (
	ChangelogKey = "Changelog/value/"
)
