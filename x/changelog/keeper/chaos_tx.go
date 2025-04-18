package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
)

// SetChaosTx set a specific chaosTx in the store from its index
func (k Keeper) SetChaosTx(ctx context.Context, chaosTx types.ChaosTx) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosTxKeyPrefix))
	b := k.cdc.MustMarshal(&chaosTx)
	store.Set(types.ChaosTxKey(
		chaosTx.Txid,
	), b)
}

// GetChaosTx returns a chaosTx from its index
func (k Keeper) GetChaosTx(
	ctx context.Context,
	txid string,

) (val types.ChaosTx, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosTxKeyPrefix))

	b := store.Get(types.ChaosTxKey(
		txid,
	))
	if b == nil {
		return val, false
	}

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveChaosTx removes a chaosTx from the store
func (k Keeper) RemoveChaosTx(
	ctx context.Context,
	txid string,

) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosTxKeyPrefix))
	store.Delete(types.ChaosTxKey(
		txid,
	))
}

// GetAllChaosTx returns all chaosTx
func (k Keeper) GetAllChaosTx(ctx context.Context) (list []types.ChaosTx) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosTxKeyPrefix))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.ChaosTx
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}
