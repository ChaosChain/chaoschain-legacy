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

func createNUsedSignature(keeper keeper.Keeper, ctx context.Context, n int) []types.UsedSignature {
	items := make([]types.UsedSignature, n)
	for i := range items {
		items[i].Signature = []byte(strconv.Itoa(i))

		keeper.SetUsedSignature(ctx, items[i])
	}
	return items
}

func TestUsedSignatureGet(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNUsedSignature(keeper, ctx, 10)
	for _, item := range items {
		rst, found := keeper.GetUsedSignature(ctx,
			item.Signature,
		)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&rst),
		)
	}
}
func TestUsedSignatureRemove(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNUsedSignature(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveUsedSignature(ctx,
			item.Signature,
		)
		_, found := keeper.GetUsedSignature(ctx,
			item.Signature,
		)
		require.False(t, found)
	}
}

func TestUsedSignatureGetAll(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	items := createNUsedSignature(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllUsedSignature(ctx)),
	)
}
