package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateProposal(goCtx context.Context, msg *types.MsgCreateProposal) (*types.MsgCreateProposalResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	proposal := msg.GetProposal()

	includedValidators := make(map[string]bool)

	var proposerVote *types.Vote
	for _, vote := range proposal.Votes {
		validatorAddr, err := vote.GetValidatorAddr()
		if err != nil {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid validator address")
		}

		validatorSignBytes, err := vote.GetValidatorSignBytes(proposal, ctx.ChainID())
		if err != nil {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to get validator sign bytes")
		}

		if err := VerifyValidatorSignature(ctx, k.Keeper, validatorAddr, validatorSignBytes, vote.Signature); err != nil {
			return nil, err
		}

		_, exists := includedValidators[vote.Validator]
		if exists {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "duplicate vote from validator %s", vote.Validator)
		}
		includedValidators[vote.Validator] = true

		if vote.Validator == msg.Proposer {
			proposerVote = vote
		}
	}
	if proposerVote == nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposer vote not found")
	}

	if proposal.Expiration < uint64(ctx.BlockHeight()) {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposal expiration time is in the past")
	}
	if proposal.Expiration > uint64(ctx.BlockHeight())+100 {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposal expiration time is too far in the future")
	}

	k.SetUsedSignature(ctx, types.UsedSignature{Signature: proposerVote.Signature})
	id := k.AppendProposal(
		ctx,
		*proposal,
	)

	err := k.agentClient.ReactProposal(ctx, proposal)
	if err != nil {
		k.Logger().Warn("failed to react to proposal", "error", err)
	}

	return &types.MsgCreateProposalResponse{
		Id: id,
		// TODO(extval): set this to true if the proposal is fast-tracked after implementation
		FastTracked: false,
	}, nil
}
