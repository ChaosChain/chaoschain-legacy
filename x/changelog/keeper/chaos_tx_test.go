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

func createNChaosTx(keeper keeper.Keeper, ctx context.Context, n int) []types.ChaosTx {
	items := make([]types.ChaosTx, n)
	for i := range items {
		items[i].Txid = strconv.Itoa(i)

		keeper.SetChaosTx(ctx, items[i])
	}
	return items
}

func TestChaosTxGet(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosTx(keeper, ctx, 10)
	for _, item := range items {
		rst, found := keeper.GetChaosTx(ctx,
			item.Txid,
		)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&rst),
		)
	}
}
func TestChaosTxRemove(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosTx(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveChaosTx(ctx,
			item.Txid,
		)
		_, found := keeper.GetChaosTx(ctx,
			item.Txid,
		)
		require.False(t, found)
	}
}

func TestChaosTxGetAll(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosTx(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllChaosTx(ctx)),
	)
}
