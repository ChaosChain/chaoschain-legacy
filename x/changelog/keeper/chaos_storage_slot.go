package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
)

// SetChaosStorageSlot set a specific chaosStorageSlot in the store from its index
func (k Keeper) SetChaosStorageSlot(ctx context.Context, chaosStorageSlot types.ChaosStorageSlot) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosStorageSlotKeyPrefix))
	b := k.cdc.MustMarshal(&chaosStorageSlot)
	store.Set(types.ChaosStorageSlotKey(
		chaosStorageSlot.Key,
	), b)
}

// GetChaosStorageSlot returns a chaosStorageSlot from its index
func (k Keeper) GetChaosStorageSlot(
	ctx context.Context,
	key string,
) (val types.ChaosStorageSlot, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosStorageSlotKeyPrefix))

	b := store.Get(types.ChaosStorageSlotKey(
		key,
	))
	if b == nil {
		return val, false
	}

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// ReadChaosStorageSlot reads a chaosStorageSlot from the store
func (k Keeper) ReadChaosStorageSlot(
	ctx context.Context,
	key string,
) (val types.ChaosStorageSlot) {
	val, found := k.GetChaosStorageSlot(ctx, key)
	if !found {
		return types.ChaosStorageSlot{Key: key, Value: ""}
	}
	return val
}

// RemoveChaosStorageSlot removes a chaosStorageSlot from the store
func (k Keeper) RemoveChaosStorageSlot(
	ctx context.Context,
	key string,

) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosStorageSlotKeyPrefix))
	store.Delete(types.ChaosStorageSlotKey(
		key,
	))
}

// GetAllChaosStorageSlot returns all chaosStorageSlot
func (k Keeper) GetAllChaosStorageSlot(ctx context.Context) (list []types.ChaosStorageSlot) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ChaosStorageSlotKeyPrefix))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.ChaosStorageSlot
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}
