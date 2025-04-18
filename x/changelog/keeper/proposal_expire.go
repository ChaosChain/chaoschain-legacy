package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
)

// SetProposalExpire set a specific proposalExpire in the store from its index
func (k Keeper) SetProposalExpire(ctx context.Context, proposalExpire types.ProposalExpire) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalExpireKeyPrefix))
	b := k.cdc.MustMarshal(&proposalExpire)
	store.Set(types.ProposalExpireKey(
		proposalExpire.Block,
	), b)
}

// GetProposalExpire returns a proposalExpire from its index
func (k Keeper) GetProposalExpire(
	ctx context.Context,
	block uint64,

) (val types.ProposalExpire, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalExpireKeyPrefix))

	b := store.Get(types.ProposalExpireKey(
		block,
	))
	if b == nil {
		return val, false
	}

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveProposalExpire removes a proposalExpire from the store
func (k Keeper) RemoveProposalExpire(
	ctx context.Context,
	block uint64,

) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalExpireKeyPrefix))
	store.Delete(types.ProposalExpireKey(
		block,
	))
}

// AppendProposalExpire appends a proposalId to the proposalExpire
func (k Keeper) AppendProposalExpire(ctx context.Context, block uint64, proposalId uint64) {
	proposalExpire, found := k.GetProposalExpire(ctx, block)
	if !found {
		proposalExpire = types.ProposalExpire{Block: block, ProposalIds: []uint64{proposalId}}
	} else {
		proposalExpire.ProposalIds = append(proposalExpire.ProposalIds, proposalId)
	}
	k.SetProposalExpire(ctx, proposalExpire)
}

// GetAllProposalExpire returns all proposalExpire
func (k Keeper) GetAllProposalExpire(ctx context.Context) (list []types.ProposalExpire) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalExpireKeyPrefix))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.ProposalExpire
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}
