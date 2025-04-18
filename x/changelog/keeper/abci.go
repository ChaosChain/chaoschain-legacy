package keeper

import (
	"fmt"

	"github.com/chaoschain/chaos-exec/x/changelog/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"golang.org/x/exp/rand"
)

func (k Keeper) EndBlockProcessProposals(ctx sdk.Context) error {
	expiredProposals, found := k.GetProposalExpire(ctx, uint64(ctx.BlockHeight()))
	if !found {
		return nil
	}

	for _, proposalId := range expiredProposals.ProposalIds {
		proposal, found := k.GetProposal(ctx, proposalId)
		if !found {
			return fmt.Errorf("proposal not found")
		}

		isQuorum, err := k.ProcessProposal(ctx, &proposal)
		if err != nil {
			return err
		}

		k.logger.Info("proposal processed", "proposal_id", proposalId, "quorum", isQuorum)
	}

	return nil
}

func (k Keeper) BeginBlockInitializeAgentClient(ctx sdk.Context) error {
	if k.agentClient == nil {
		privValidator := ctx.PrivValidator()
		if privValidator == nil {
			return fmt.Errorf("privValidator is not set")
		}

		valPubKey, err := privValidator.GetPubKey()
		if err != nil {
			return fmt.Errorf("failed to get pubkey: %w", err)
		}

		consAddr := sdk.ConsAddress(valPubKey.Address())

		k.agentClient, err = types.NewAgentClient("", ctx.ChainID(), consAddr.String(), nil)
		if err != nil {
			return fmt.Errorf("failed to create agent client: %w", err)
		}
	}

	activeEndpoint := k.agentClient.GetEndpoint()

	var newEndpoint string
	agent, found := k.GetAgent(ctx, k.agentClient.GetValidator())
	if !found {
		newEndpoint = ""
	} else {
		newEndpoint = agent.Endpoint
	}

	if activeEndpoint != newEndpoint {
		err := k.agentClient.SetNewEndpoint(ctx, newEndpoint)
		if err != nil {
			return fmt.Errorf("failed to set new endpoint: %w", err)
		}
	}

	return nil
}

func (k Keeper) BeginBlockSignProposalsAndVotes(ctx sdk.Context) error {
	pollProposalResp, err := k.agentClient.PollProposal(ctx)
	if err != nil {
		return fmt.Errorf("failed to poll proposal: %w", err)
	}

	if pollProposalResp.Content != "" {
		salt := rand.Uint64()

		proposalInstance := types.Proposal{
			Content:    pollProposalResp.Content,
			Expiration: pollProposalResp.Expiration,
		}

		vote := types.Vote{
			Status: types.VoteStatus_VOTE_STATUS_YAY,
			Reason: "",
			Salt:   salt,
		}

		voteSignBytes, err := vote.GetValidatorSignBytes(&proposalInstance, ctx.ChainID())
		if err != nil {
			return fmt.Errorf("failed to get vote sign bytes: %w", err)
		}

		signature, err := ctx.PrivValidator().SignBytes(voteSignBytes)
		if err != nil {
			return fmt.Errorf("failed to sign vote: %w", err)
		}

		err = k.agentClient.ReceiveSignedProposal(ctx, proposalInstance.Content, proposalInstance.Expiration, signature, salt)
		if err != nil {
			return fmt.Errorf("failed to receive signed proposal: %w", err)
		}
	}

	pollVoteResp, err := k.agentClient.PollVote(ctx)
	if err != nil {
		return fmt.Errorf("failed to poll vote: %w", err)
	}

	for _, vote := range pollVoteResp.ProposalVotes {
		salt := rand.Uint64()

		proposal, found := k.GetProposal(ctx, vote.ProposalID)
		if !found {
			return fmt.Errorf("proposal not found")
		}

		voteInstance := types.Vote{
			Status: vote.VoteStatus,
			Reason: vote.Reason,
			Salt:   salt,
		}

		voteSignBytes, err := voteInstance.GetValidatorSignBytes(&proposal, ctx.ChainID())
		if err != nil {
			return fmt.Errorf("failed to get vote sign bytes: %w", err)
		}

		signature, err := ctx.PrivValidator().SignBytes(voteSignBytes)
		if err != nil {
			return fmt.Errorf("failed to sign vote: %w", err)
		}

		err = k.agentClient.ReceiveSignedVote(ctx, vote.ProposalID, voteInstance.Status, voteInstance.Reason, signature, salt)
		if err != nil {
			return fmt.Errorf("failed to receive signed vote: %w", err)
		}
	}

	return nil
}
