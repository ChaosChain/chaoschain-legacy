package types

import (
	fmt "fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgVoteProposal{}

func NewMsgVoteProposal(creator string, proposalId uint64, vote *Vote) *MsgVoteProposal {
	return &MsgVoteProposal{
		Creator:    creator,
		ProposalId: proposalId,
		Vote:       vote,
	}
}

func (msg *MsgVoteProposal) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	if msg.Vote == nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "invalid creator address (%s)", err)
	}
	return msg.Vote.ValidateBasic()
}

func (msg *MsgVoteProposal) GetValidatorSignBytes(proposal *Proposal, chainID string) ([]byte, error) {
	if proposal.Id != msg.ProposalId {
		return nil, fmt.Errorf("proposal id mismatch, expected %d, got %d", proposal.Id, msg.ProposalId)
	}

	signBytes, err := msg.Vote.GetValidatorSignBytes(proposal, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to get validator sign bytes: %w", err)
	}

	return signBytes, nil
}
