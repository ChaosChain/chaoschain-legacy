package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
)

// SetChangelog set changelog in the store
func (k Keeper) SetChangelog(ctx context.Context, changelog types.Changelog) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChangelogKey))
	b := k.cdc.MustMarshal(&changelog)
	store.Set([]byte{0}, b)
}

// GetChangelog returns changelog
func (k Keeper) GetChangelog(ctx context.Context) (val types.Changelog, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChangelogKey))

	b := store.Get([]byte{0})
	if b == nil {
		return val, false
	}

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveChangelog removes changelog from the store
func (k Keeper) RemoveChangelog(ctx context.Context) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChangelogKey))
	store.Delete([]byte{0})
}
