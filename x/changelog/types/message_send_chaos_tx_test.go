package types

import (
	"testing"

	"github.com/chaoschain/chaos-exec/testutil/sample"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"
)

func TestMsgSendChaosTx_ValidateBasic(t *testing.T) {
	tests := []struct {
		name string
		msg  MsgSendChaosTx
		err  error
	}{
		{
			name: "invalid address",
			msg: MsgSendChaosTx{
				Creator: "invalid_address",
			},
			err: sdkerrors.ErrInvalidAddress,
		}, {
			name: "valid address",
			msg: MsgSendChaosTx{
				Creator: sample.AccAddress(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.ValidateBasic()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
		})
	}
}
