package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/x/extval/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := keepertest.ExtvalKeeper(t)
	params := types.DefaultParams()

	require.NoError(t, k.SetParams(ctx, params))
	require.EqualValues(t, params, k.GetParams(ctx))
}
