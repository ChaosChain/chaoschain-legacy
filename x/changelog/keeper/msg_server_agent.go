package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) UpsertAgent(goCtx context.Context, msg *types.MsgUpsertAgent) (*types.MsgUpsertAgentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	agentEntry := msg.GetAgentEntry()

	validatorSignBytes, err := agentEntry.GetValidatorSignBytes(ctx.ChainID(), msg.Salt)
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to get validator sign bytes")
	}

	validatorAddr, err := agentEntry.GetValidatorAddr()
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to get validator address")
	}

	if err := VerifyValidatorSignature(ctx, k.Keeper, validatorAddr, validatorSignBytes, msg.Signature); err != nil {
		return nil, err
	}

	k.SetUsedSignature(ctx, types.UsedSignature{Signature: msg.Signature})
	k.SetAgent(ctx, *agentEntry)

	return &types.MsgUpsertAgentResponse{}, nil
}
