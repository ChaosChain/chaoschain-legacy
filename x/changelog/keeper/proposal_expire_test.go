package keeper_test

import (
	"context"
	"strconv"
	"testing"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/testutil/nullify"
	"github.com/chaoschain/chaos-exec/x/changelog/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/stretchr/testify/require"
)

// Prevent strconv unused error
var _ = strconv.IntSize

func createNProposalExpire(keeper keeper.Keeper, ctx context.Context, n int) []types.ProposalExpire {
	items := make([]types.ProposalExpire, n)
	for i := range items {
		items[i].Block = uint64(i)

		keeper.SetProposalExpire(ctx, items[i])
	}
	return items
}

func TestProposalExpireGet(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNProposalExpire(keeper, ctx, 10)
	for _, item := range items {
		rst, found := keeper.GetProposalExpire(ctx,
			item.Block,
		)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&rst),
		)
	}
}
func TestProposalExpireRemove(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNProposalExpire(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveProposalExpire(ctx,
			item.Block,
		)
		_, found := keeper.GetProposalExpire(ctx,
			item.Block,
		)
		require.False(t, found)
	}
}

func TestProposalExpireGetAll(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNProposalExpire(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllProposalExpire(ctx)),
	)
}
