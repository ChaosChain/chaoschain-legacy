package keeper

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func VerifyValidatorSignature(ctx sdk.Context, k Keeper, validatorAddr sdk.ValAddress, msg []byte, signature []byte) error {
	validator, err := k.stakingKeeper.GetValidator(ctx, validatorAddr)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrUnknownAddress, "validator not found")
	}

	pubKey, err := validator.ConsPubKey()
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrUnknownAddress, "validator pubkey not found")
	}

	valid := pubKey.VerifySignature(msg, signature)
	if !valid {
		return errorsmod.Wrapf(sdkerrors.ErrUnauthorized, "invalid validator signature")
	}

	_, found := k.GetUsedSignature(ctx, signature)
	if found {
		return errorsmod.Wrapf(sdkerrors.ErrUnauthorized, "signature already used")
	}

	return nil
}
