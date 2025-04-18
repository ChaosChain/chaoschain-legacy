package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/testutil/nullify"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

func TestChangelogQuery(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	item := createTestChangelog(keeper, ctx)
	tests := []struct {
		desc     string
		request  *types.QueryGetChangelogRequest
		response *types.QueryGetChangelogResponse
		err      error
	}{
		{
			desc:     "First",
			request:  &types.QueryGetChangelogRequest{},
			response: &types.QueryGetChangelogResponse{Changelog: item},
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := keeper.Changelog(ctx, tc.request)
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
