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

func (k Keeper) UsedSignatureAll(ctx context.Context, req *types.QueryAllUsedSignatureRequest) (*types.QueryAllUsedSignatureResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var usedSignatures []types.UsedSignature

	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	usedSignatureStore := prefix.NewStore(store, types.KeyPrefix(types.UsedSignatureKeyPrefix))

	pageRes, err := query.Paginate(usedSignatureStore, req.Pagination, func(key []byte, value []byte) error {
		var usedSignature types.UsedSignature
		if err := k.cdc.Unmarshal(value, &usedSignature); err != nil {
			return err
		}

		usedSignatures = append(usedSignatures, usedSignature)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllUsedSignatureResponse{UsedSignature: usedSignatures, Pagination: pageRes}, nil
}

func (k Keeper) UsedSignature(ctx context.Context, req *types.QueryGetUsedSignatureRequest) (*types.QueryGetUsedSignatureResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, found := k.GetUsedSignature(
		ctx,
		req.Signature,
	)
	if !found {
		return nil, status.Error(codes.NotFound, "not found")
	}

	return &types.QueryGetUsedSignatureResponse{UsedSignature: val}, nil
}
