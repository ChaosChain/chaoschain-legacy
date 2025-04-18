package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) VoteProposal(goCtx context.Context, msg *types.MsgVoteProposal) (*types.MsgVoteProposalResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	proposal, found := k.GetProposal(ctx, msg.ProposalId)
	if !found {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposal not found")
	}

	vote := msg.GetVote()
	validatorAddr, err := vote.GetValidatorAddr()
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid validator address")
	}

	for _, existingVote := range proposal.Votes {
		if existingVote.Validator == validatorAddr.String() {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "validator has already voted")
		}
	}

	validatorSignBytes, err := vote.GetValidatorSignBytes(&proposal, ctx.ChainID())
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to get validator sign bytes")
	}

	if err := VerifyValidatorSignature(ctx, k.Keeper, validatorAddr, validatorSignBytes, vote.Signature); err != nil {
		return nil, err
	}

	if proposal.Expiration < uint64(ctx.BlockHeight()) {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposal expired")
	}

	k.SetUsedSignature(ctx, types.UsedSignature{Signature: vote.Signature})
	k.AppendVote(ctx, proposal.Id, vote)

	err = k.agentClient.ReactVote(ctx, proposal.Id, vote)
	if err != nil {
		k.Logger().Warn("failed to react to vote", "error", err)
	}

	return &types.MsgVoteProposalResponse{}, nil
}
