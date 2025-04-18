package keeper

import (
	"context"
	"encoding/binary"
	"fmt"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetProposalCount get the total number of proposal
func (k Keeper) GetProposalCount(ctx context.Context) uint64 {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, []byte{})
	byteKey := types.KeyPrefix(types.ProposalCountKey)
	bz := store.Get(byteKey)

	// Count doesn't exist: no element
	if bz == nil {
		return 0
	}

	// Parse bytes
	return binary.BigEndian.Uint64(bz)
}

// SetProposalCount set the total number of proposal
func (k Keeper) SetProposalCount(ctx context.Context, count uint64) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, []byte{})
	byteKey := types.KeyPrefix(types.ProposalCountKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, count)
	store.Set(byteKey, bz)
}

// AppendProposal appends a proposal in the store with a new id and update the count
func (k Keeper) AppendProposal(
	ctx context.Context,
	proposal types.Proposal,
) uint64 {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	// Create the proposal
	count := k.GetProposalCount(ctx)

	// Set the ID of the appended value
	proposal.Id = count
	proposal.Block = uint64(sdkCtx.BlockHeight())

	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalKey))
	appendedValue := k.cdc.MustMarshal(&proposal)
	store.Set(GetProposalIDBytes(proposal.Id), appendedValue)

	// Update proposal count
	k.SetProposalCount(ctx, count+1)

	return count
}

// AppendVote appends a vote to an existing proposal
func (k Keeper) AppendVote(
	ctx context.Context,
	proposalID uint64,
	vote *types.Vote,
) error {
	// Get the proposal
	proposal, found := k.GetProposal(ctx, proposalID)
	if !found {
		return fmt.Errorf("proposal not found: %d", proposalID)
	}

	// Append the vote to the proposal
	proposal.Votes = append(proposal.Votes, vote)

	// Update the proposal in the store
	k.SetProposal(ctx, proposal)

	return nil
}

// SetProposal set a specific proposal in the store
func (k Keeper) SetProposal(ctx context.Context, proposal types.Proposal) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalKey))
	b := k.cdc.MustMarshal(&proposal)
	store.Set(GetProposalIDBytes(proposal.Id), b)
}

// GetProposal returns a proposal from its id
func (k Keeper) GetProposal(ctx context.Context, id uint64) (val types.Proposal, found bool) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalKey))
	b := store.Get(GetProposalIDBytes(id))
	if b == nil {
		return val, false
	}
	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveProposal removes a proposal from the store
func (k Keeper) RemoveProposal(ctx context.Context, id uint64) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalKey))
	store.Delete(GetProposalIDBytes(id))
}

// GetAllProposal returns all proposal
func (k Keeper) GetAllProposal(ctx context.Context) (list []types.Proposal) {
	storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.ProposalKey))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.Proposal
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}

// GetProposalIDBytes returns the byte representation of the ID
func GetProposalIDBytes(id uint64) []byte {
	bz := types.KeyPrefix(types.ProposalKey)
	bz = append(bz, []byte("/")...)
	bz = binary.BigEndian.AppendUint64(bz, id)
	return bz
}
