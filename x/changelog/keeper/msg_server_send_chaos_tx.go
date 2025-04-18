package keeper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	errorsmod "cosmossdk.io/errors"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) SendChaosTx(goCtx context.Context, msg *types.MsgSendChaosTx) (*types.MsgSendChaosTxResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}

	// TODO(extval): better txid generation
	contentHash := sha256.Sum256([]byte(msg.Content))
	var encodedTxData []byte
	encodedTxData = append(encodedTxData, creator...)
	encodedTxData = append(encodedTxData, contentHash[:]...)
	encodedTxData = append(encodedTxData, sdk.Uint64ToBigEndian(uint64(ctx.BlockHeight()))...)
	encodedTxDataHash := sha256.Sum256(encodedTxData)
	txid := "0x" + hex.EncodeToString(encodedTxDataHash[:])

	diff := []*types.ChaosTxDiffEntry{}
	if k.agentClient != nil {
		diff, err = k.agentClient.ExecuteChaosTx(ctx, uint64(ctx.BlockHeight()), msg.Content, msg.Creator)
		if err != nil {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "failed to process chaos tx: %s", err)
		}
	}

	for _, diffEntry := range diff {
		k.SetChaosStorageSlot(ctx, types.ChaosStorageSlot{
			Key:   diffEntry.Key,
			Value: diffEntry.Value,
		})
	}

	k.SetChaosTx(ctx, types.ChaosTx{
		Txid: txid,
		Diff: diff,
	})

	return &types.MsgSendChaosTxResponse{
		Txid: txid,
	}, nil
}
