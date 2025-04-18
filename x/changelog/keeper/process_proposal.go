package keeper

import (
	"fmt"

	"cosmossdk.io/math"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	QuorumNumerator   = 2
	QuorumDenominator = 3
)

// HandleSuccessfulProposal handles a successful proposal
func (k Keeper) HandleSuccessfulProposal(ctx sdk.Context, proposal *types.Proposal) error {
	changelog, found := k.GetChangelog(ctx)
	if !found {
		return fmt.Errorf("changelog not found")
	}

	changelog.Block = uint64(ctx.BlockHeight())
	changelog.Iterations++
	changelog.ProposalIds = append(changelog.ProposalIds, proposal.Id)
	changelog.Content = changelog.Content + "\n" + proposal.Content

	k.SetChangelog(ctx, changelog)

	err := k.agentClient.ReactUpdateChangelog(ctx, &changelog)
	if err != nil {
		k.Logger().Warn("failed to react to changelog", "error", err)
	}

	return nil
}

// ProcessProposal processes a proposal
// It assumes the proposal and votes are already verified
// It will return an error if the proposal is not valid or making it effective fails
func (k Keeper) ProcessProposal(ctx sdk.Context, proposal *types.Proposal) (bool, error) {
	quorum, err := k.VerifyProposalQuorum(ctx, proposal)
	if err != nil {
		return false, fmt.Errorf("failed to verify proposal quorum: %w", err)
	}

	if !quorum {
		return false, nil
	}

	return true, k.HandleSuccessfulProposal(ctx, proposal)
}

// VerifyProposalQuorum verifies if the proposal has enough votes to be processed
// It assumes all the votes are already verified
func (k Keeper) VerifyProposalQuorum(ctx sdk.Context, proposal *types.Proposal) (bool, error) {
	totalPower, err := k.stakingKeeper.GetLastTotalPower(ctx)
	if err != nil {
		return false, err
	}

	yayPower := math.NewInt(0)
	abstainPower := math.NewInt(0)

	for _, vote := range proposal.Votes {
		validatorAddr, err := vote.GetValidatorAddr()
		if err != nil {
			return false, err
		}

		validatorPower, err := k.stakingKeeper.GetLastValidatorPower(ctx, validatorAddr)
		if err != nil {
			k.Logger().Warn("failed to get validator power, could have been unbonded", "error", err)
			continue
		}

		switch vote.Status {
		case types.VoteStatus_VOTE_STATUS_YAY:
			yayPower = yayPower.Add(math.NewInt(validatorPower))
		case types.VoteStatus_VOTE_STATUS_ABSTAIN:
		case types.VoteStatus_VOTE_STATUS_UNSPECIFIED:
			abstainPower = abstainPower.Add(math.NewInt(validatorPower))
		default:
		}
	}

	expectedPower := totalPower.Sub(abstainPower).MulRaw(QuorumNumerator).QuoRaw(QuorumDenominator)

	return yayPower.GTE(expectedPower), nil
}
