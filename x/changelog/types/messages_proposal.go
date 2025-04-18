package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgCreateProposal{}

func NewMsgCreateProposal(creator string, content string, proposer string, expiration uint64, votes []*Vote) *MsgCreateProposal {
	return &MsgCreateProposal{
		Creator:    creator,
		Content:    content,
		Proposer:   proposer,
		Expiration: expiration,
		Votes:      votes,
	}
}

func (msg *MsgCreateProposal) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	_, err = sdk.ValAddressFromBech32(msg.Proposer)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid proposer address (%s)", err)
	}
	return msg.GetProposal().ValidateBasic()
}

func (msg *MsgCreateProposal) GetProposal() *Proposal {
	return &Proposal{
		Creator:    msg.Creator,
		Content:    msg.Content,
		Proposer:   msg.Proposer,
		Expiration: msg.Expiration,
		Votes:      msg.Votes,
	}
}
