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

func (k Keeper) ChaosTxAll(ctx context.Context, req *types.QueryAllChaosTxRequest) (*types.QueryAllChaosTxResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var chaosTxs []types.ChaosTx

	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	chaosTxStore := prefix.NewStore(store, types.KeyPrefix(types.ChaosTxKeyPrefix))

	pageRes, err := query.Paginate(chaosTxStore, req.Pagination, func(key []byte, value []byte) error {
		var chaosTx types.ChaosTx
		if err := k.cdc.Unmarshal(value, &chaosTx); err != nil {
			return err
		}

		chaosTxs = append(chaosTxs, chaosTx)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllChaosTxResponse{ChaosTx: chaosTxs, Pagination: pageRes}, nil
}

func (k Keeper) ChaosTx(ctx context.Context, req *types.QueryGetChaosTxRequest) (*types.QueryGetChaosTxResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, found := k.GetChaosTx(
		ctx,
		req.Txid,
	)
	if !found {
		return nil, status.Error(codes.NotFound, "not found")
	}

	return &types.QueryGetChaosTxResponse{ChaosTx: val}, nil
}
