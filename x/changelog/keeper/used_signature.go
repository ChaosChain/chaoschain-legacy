package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
)

// SetUsedSignature set a specific usedSignature in the store from its index
func (k Keeper) SetUsedSignature(ctx context.Context, usedSignature types.UsedSignature) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.UsedSignatureKeyPrefix))
	b := k.cdc.MustMarshal(&usedSignature)
	store.Set(types.UsedSignatureKey(
		usedSignature.Signature,
	), b)
}

// GetUsedSignature returns a usedSignature from its index
func (k Keeper) GetUsedSignature(
	ctx context.Context,
	signature []byte,
) (val types.UsedSignature, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.UsedSignatureKeyPrefix))

	b := store.Get(types.UsedSignatureKey(
		signature,
	))
	if b == nil {
		return val, false
	}

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveUsedSignature removes a usedSignature from the store
func (k Keeper) RemoveUsedSignature(
	ctx context.Context,
	signature []byte,
) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.UsedSignatureKeyPrefix))
	store.Delete(types.UsedSignatureKey(
		signature,
	))
}

// GetAllUsedSignature returns all usedSignature
func (k Keeper) GetAllUsedSignature(ctx context.Context) (list []types.UsedSignature) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.UsedSignatureKeyPrefix))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.UsedSignature
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}
