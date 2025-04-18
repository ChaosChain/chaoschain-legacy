package keeper_test

import (
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/testutil/nullify"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

// Prevent strconv unused error
var _ = strconv.IntSize

func TestProposalExpireQuerySingle(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	msgs := createNProposalExpire(keeper, ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetProposalExpireRequest
		response *types.QueryGetProposalExpireResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetProposalExpireRequest{
				Block: msgs[0].Block,
			},
			response: &types.QueryGetProposalExpireResponse{ProposalExpire: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetProposalExpireRequest{
				Block: msgs[1].Block,
			},
			response: &types.QueryGetProposalExpireResponse{ProposalExpire: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetProposalExpireRequest{
				Block: 100000,
			},
			err: status.Error(codes.NotFound, "not found"),
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := keeper.ProposalExpire(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.Equal(t,
					nullify.Fill(tc.response),
					nullify.Fill(response),
				)
			}
		})
	}
}

func TestProposalExpireQueryPaginated(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	msgs := createNProposalExpire(keeper, ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllProposalExpireRequest {
		return &types.QueryAllProposalExpireRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := keeper.ProposalExpireAll(ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ProposalExpire), step)
			require.Subset(t,
				nullify.Fill(msgs),
				nullify.Fill(resp.ProposalExpire),
			)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := keeper.ProposalExpireAll(ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ProposalExpire), step)
			require.Subset(t,
				nullify.Fill(msgs),
				nullify.Fill(resp.ProposalExpire),
			)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := keeper.ProposalExpireAll(ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.ElementsMatch(t,
			nullify.Fill(msgs),
			nullify.Fill(resp.ProposalExpire),
		)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := keeper.ProposalExpireAll(ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
