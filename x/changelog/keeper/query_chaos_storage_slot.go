package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChaosStorageSlotAll(ctx context.Context, req *types.QueryAllChaosStorageSlotRequest) (*types.QueryAllChaosStorageSlotResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var chaosStorageSlots []types.ChaosStorageSlot

	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	chaosStorageSlotStore := prefix.NewStore(store, types.KeyPrefix(types.ChaosStorageSlotKeyPrefix))

	pageRes, err := query.Paginate(chaosStorageSlotStore, req.Pagination, func(key []byte, value []byte) error {
		var chaosStorageSlot types.ChaosStorageSlot
		if err := k.cdc.Unmarshal(value, &chaosStorageSlot); err != nil {
			return err
		}

		chaosStorageSlots = append(chaosStorageSlots, chaosStorageSlot)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllChaosStorageSlotResponse{ChaosStorageSlot: chaosStorageSlots, Pagination: pageRes}, nil
}

func (k Keeper) ChaosStorageSlot(ctx context.Context, req *types.QueryGetChaosStorageSlotRequest) (*types.QueryGetChaosStorageSlotResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, found := k.GetChaosStorageSlot(
		ctx,
		req.Key,
	)
	if !found {
		return nil, status.Error(codes.NotFound, "not found")
	}

	return &types.QueryGetChaosStorageSlotResponse{ChaosStorageSlot: val}, nil
}
