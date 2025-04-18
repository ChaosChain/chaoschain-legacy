package types

import (
	"crypto/sha256"
	fmt "fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	AgentSignBytesPrefix          = "Agent"
	AgentValidatorSignBytesPrefix = "AgentValidator"
)

func (a *Agent) GetSignBytes() ([]byte, error) {
	validatorBytes, err := sdk.ValAddressFromBech32(a.Validator)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	endpointHash := sha256.Sum256([]byte(a.Endpoint))

	var signBytes []byte
	signBytes = append(signBytes, []byte(AgentSignBytesPrefix)...)
	signBytes = append(signBytes, validatorBytes...)
	signBytes = append(signBytes, endpointHash[:]...)

	return signBytes, nil
}

func (a *Agent) GetValidatorSignBytes(chainID string, salt uint64) ([]byte, error) {
	agentBytes, err := a.GetSignBytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get sign bytes: %w", err)
	}
	agentBytesHash := sha256.Sum256(agentBytes)

	chainIDHash := sha256.Sum256([]byte(chainID))

	var signBytes []byte
	signBytes = append(signBytes, []byte(AgentValidatorSignBytesPrefix)...)
	signBytes = append(signBytes, agentBytesHash[:]...)
	signBytes = append(signBytes, chainIDHash[:]...)
	signBytes = append(signBytes, sdk.Uint64ToBigEndian(salt)...)

	return signBytes, nil
}

func (a *Agent) GetValidatorAddr() (sdk.ValAddress, error) {
	validatorAddr, err := sdk.ValAddressFromBech32(a.Validator)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	return validatorAddr, nil
}
