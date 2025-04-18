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

func (k Keeper) ProposalExpireAll(ctx context.Context, req *types.QueryAllProposalExpireRequest) (*types.QueryAllProposalExpireResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var proposalExpires []types.ProposalExpire

	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	proposalExpireStore := prefix.NewStore(store, types.KeyPrefix(types.ProposalExpireKeyPrefix))

	pageRes, err := query.Paginate(proposalExpireStore, req.Pagination, func(key []byte, value []byte) error {
		var proposalExpire types.ProposalExpire
		if err := k.cdc.Unmarshal(value, &proposalExpire); err != nil {
			return err
		}

		proposalExpires = append(proposalExpires, proposalExpire)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllProposalExpireResponse{ProposalExpire: proposalExpires, Pagination: pageRes}, nil
}

func (k Keeper) ProposalExpire(ctx context.Context, req *types.QueryGetProposalExpireRequest) (*types.QueryGetProposalExpireResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, found := k.GetProposalExpire(
		ctx,
		req.Block,
	)
	if !found {
		return nil, status.Error(codes.NotFound, "not found")
	}

	return &types.QueryGetProposalExpireResponse{ProposalExpire: val}, nil
}
