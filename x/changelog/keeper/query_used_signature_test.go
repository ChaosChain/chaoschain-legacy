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

func TestUsedSignatureQuerySingle(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	msgs := createNUsedSignature(keeper, ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetUsedSignatureRequest
		response *types.QueryGetUsedSignatureResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetUsedSignatureRequest{
				Signature: msgs[0].Signature,
			},
			response: &types.QueryGetUsedSignatureResponse{UsedSignature: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetUsedSignatureRequest{
				Signature: msgs[1].Signature,
			},
			response: &types.QueryGetUsedSignatureResponse{UsedSignature: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetUsedSignatureRequest{
				Signature: []byte(strconv.Itoa(100000)),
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
			response, err := keeper.UsedSignature(ctx, tc.request)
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

func TestUsedSignatureQueryPaginated(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	msgs := createNUsedSignature(keeper, ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllUsedSignatureRequest {
		return &types.QueryAllUsedSignatureRequest{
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
			resp, err := keeper.UsedSignatureAll(ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.UsedSignature), step)
			require.Subset(t,
				nullify.Fill(msgs),
				nullify.Fill(resp.UsedSignature),
			)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := keeper.UsedSignatureAll(ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.UsedSignature), step)
			require.Subset(t,
				nullify.Fill(msgs),
				nullify.Fill(resp.UsedSignature),
			)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := keeper.UsedSignatureAll(ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.ElementsMatch(t,
			nullify.Fill(msgs),
			nullify.Fill(resp.UsedSignature),
		)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := keeper.UsedSignatureAll(ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
