package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgSendChaosTx{}

func NewMsgSendChaosTx(creator string, content string) *MsgSendChaosTx {
	return &MsgSendChaosTx{
		Creator: creator,
		Content: content,
	}
}

func (msg *MsgSendChaosTx) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
