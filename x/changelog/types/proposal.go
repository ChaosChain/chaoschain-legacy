package types

import (
	"crypto/sha256"
	fmt "fmt"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const (
	ProposalSignBytesPrefix      = "Proposal"
	VoteSignBytesPrefix          = "Vote"
	VoteValidatorSignBytesPrefix = "VoteValidator"
)

func (p *Proposal) GetSignBytes() []byte {
	contentHash := sha256.Sum256([]byte(p.Content))
	expiration := sdk.Uint64ToBigEndian(p.Expiration)

	var signBytes []byte
	signBytes = append(signBytes, []byte(ProposalSignBytesPrefix)...)
	signBytes = append(signBytes, contentHash[:]...)
	signBytes = append(signBytes, expiration...)

	return signBytes
}

func (p *Proposal) ValidateBasic() error {
	_, err := sdk.ValAddressFromBech32(p.Proposer)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid proposer address (%s)", err)
	}
	_, err = sdk.AccAddressFromBech32(p.Creator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}

	var proposerVote *Vote
	includedValidators := make(map[string]bool)
	for _, vote := range p.Votes {
		if err := vote.ValidateBasic(); err != nil {
			return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "invalid vote: %s", err)
		}
		if _, exists := includedValidators[vote.Validator]; exists {
			return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "duplicate vote from validator %s", vote.Validator)
		}
		includedValidators[vote.Validator] = true
		if vote.Validator == p.Proposer {
			proposerVote = vote
		}
	}
	if proposerVote == nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "proposer vote not found")
	}

	return nil
}

func (v *Vote) ValidateBasic() error {
	_, err := sdk.ValAddressFromBech32(v.Validator)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid validator address (%s)", err)
	}

	return nil
}

func (v *Vote) GetSignBytes() ([]byte, error) {
	statusHash := sha256.Sum256([]byte(v.Status.String()))
	validatorBytes, err := sdk.ValAddressFromBech32(v.Validator)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}

	var signBytes []byte
	signBytes = append(signBytes, []byte(VoteSignBytesPrefix)...)
	signBytes = append(signBytes, validatorBytes...)
	signBytes = append(signBytes, statusHash[:]...)
	signBytes = append(signBytes, sdk.Uint64ToBigEndian(v.Salt)...)

	return signBytes, nil
}

func (v *Vote) GetValidatorSignBytes(proposal *Proposal, chainID string) ([]byte, error) {
	proposalBytes := proposal.GetSignBytes()
	proposalBytesHash := sha256.Sum256(proposalBytes)

	voteBytes, err := v.GetSignBytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get vote sign bytes: %w", err)
	}
	voteBytesHash := sha256.Sum256(voteBytes)

	chainIDHash := sha256.Sum256([]byte(chainID))

	var signBytes []byte
	signBytes = append(signBytes, []byte(VoteValidatorSignBytesPrefix)...)
	signBytes = append(signBytes, proposalBytesHash[:]...)
	signBytes = append(signBytes, voteBytesHash[:]...)
	signBytes = append(signBytes, chainIDHash[:]...)

	return signBytes, nil
}

func (v *Vote) GetValidatorAddr() (sdk.ValAddress, error) {
	validatorAddr, err := sdk.ValAddressFromBech32(v.Validator)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	return validatorAddr, nil
}
