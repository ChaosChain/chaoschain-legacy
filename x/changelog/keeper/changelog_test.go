package keeper_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/testutil/nullify"
	"github.com/chaoschain/chaos-exec/x/changelog/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

func createTestChangelog(keeper keeper.Keeper, ctx context.Context) types.Changelog {
	item := types.Changelog{}
	keeper.SetChangelog(ctx, item)
	return item
}

func TestChangelogGet(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	item := createTestChangelog(keeper, ctx)
	rst, found := keeper.GetChangelog(ctx)
	require.True(t, found)
	require.Equal(t,
		nullify.Fill(&item),
		nullify.Fill(&rst),
	)
}

func TestChangelogRemove(t *testing.T) {
	keeper, ctx := keepertest.ChangelogKeeper(t)
	createTestChangelog(keeper, ctx)
	keeper.RemoveChangelog(ctx)
	_, found := keeper.GetChangelog(ctx)
	require.False(t, found)
}
