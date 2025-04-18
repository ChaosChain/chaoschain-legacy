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

func createNChaosStorageSlot(keeper keeper.Keeper, ctx context.Context, n int) []types.ChaosStorageSlot {
	items := make([]types.ChaosStorageSlot, n)
	for i := range items {
		items[i].Key = strconv.Itoa(i)

		keeper.SetChaosStorageSlot(ctx, items[i])
	}
	return items
}

func TestChaosStorageSlotGet(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosStorageSlot(keeper, ctx, 10)
	for _, item := range items {
		rst, found := keeper.GetChaosStorageSlot(ctx,
			item.Key,
		)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&rst),
		)
	}
}
func TestChaosStorageSlotRemove(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosStorageSlot(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveChaosStorageSlot(ctx,
			item.Key,
		)
		_, found := keeper.GetChaosStorageSlot(ctx,
			item.Key,
		)
		require.False(t, found)
	}
}

func TestChaosStorageSlotGetAll(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNChaosStorageSlot(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllChaosStorageSlot(ctx)),
	)
}
