package types

import (
	fmt "fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgUpsertAgent{}

func NewMsgUpsertAgent(
	creator string,
	validator string,
	endpoint string,
	signature []byte,
	salt uint64,
) *MsgUpsertAgent {
	return &MsgUpsertAgent{
		Creator:   creator,
		Validator: validator,
		Endpoint:  endpoint,
		Signature: signature,
		Salt:      salt,
	}
}

func (msg *MsgUpsertAgent) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	_, err = sdk.ValAddressFromBech32(msg.Validator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid validator address (%s)", err)
	}
	return nil
}

func (msg *MsgUpsertAgent) GetValidatorSignBytes(chainID string) ([]byte, error) {
	agent := msg.GetAgentEntry()
	agentBytes, err := agent.GetValidatorSignBytes(chainID, msg.Salt)
	if err != nil {
		return nil, fmt.Errorf("failed to get validator sign bytes: %w", err)
	}

	return agentBytes, nil
}

func (msg *MsgUpsertAgent) GetAgentEntry() *Agent {
	return &Agent{
		Validator: msg.Validator,
		Endpoint:  msg.Endpoint,
		Creator:   msg.Creator,
	}
}
