package keeper_test

import (
	"strconv"
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

// Prevent strconv unused error
var _ = strconv.IntSize

func TestAgentMsgServerUpdate(t *testing.T) {
	creator := "A"

	tests := []struct {
		desc    string
		request *types.MsgUpsertAgent
		err     error
	}{
		{
			desc: "Completed",
			request: &types.MsgUpsertAgent{Creator: creator,
				Validator: strconv.Itoa(0),
			},
		},
		{
			desc: "Unauthorized",
			request: &types.MsgUpsertAgent{Creator: "B",
				Validator: strconv.Itoa(0),
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "KeyNotFound",
			request: &types.MsgUpsertAgent{Creator: creator,
				Validator: strconv.Itoa(100000),
			},
			err: sdkerrors.ErrKeyNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			k, ctx := keepertest.ChangelogKeeper(t)
			srv := keeper.NewMsgServerImpl(k)
			expected := &types.MsgUpsertAgent{Creator: creator,
				Validator: strconv.Itoa(0),
			}
			_, err := srv.UpsertAgent(ctx, expected)
			require.NoError(t, err)

			_, err = srv.UpsertAgent(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, found := k.GetAgent(ctx,
					expected.Validator,
				)
				require.True(t, found)
				require.Equal(t, expected.Creator, rst.Creator)
			}
		})
	}
}
