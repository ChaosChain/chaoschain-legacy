package changelog

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/chaoschain/chaos-exec/x/changelog/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func InitGenesis(ctx sdk.Context, k keeper.Keeper, genState types.GenesisState) {
	// Set all the proposal
	for _, elem := range genState.ProposalList {
		k.SetProposal(ctx, elem)
	}

	// Set proposal count
	k.SetProposalCount(ctx, genState.ProposalCount)
	// Set if defined
	if genState.Changelog != nil {
		k.SetChangelog(ctx, *genState.Changelog)
	}
	// Set all the agent
	for _, elem := range genState.AgentList {
		k.SetAgent(ctx, elem)
	}
	// Set all the usedSignature
	for _, elem := range genState.UsedSignatureList {
		k.SetUsedSignature(ctx, elem)
	}
	// Set all the proposalExpire
	for _, elem := range genState.ProposalExpireList {
		k.SetProposalExpire(ctx, elem)
	}
	// Set all the chaosStorageSlot
	for _, elem := range genState.ChaosStorageSlotList {
		k.SetChaosStorageSlot(ctx, elem)
	}
	// Set all the chaosTx
	for _, elem := range genState.ChaosTxList {
		k.SetChaosTx(ctx, elem)
	}
	// this line is used by starport scaffolding # genesis/module/init
	if err := k.SetParams(ctx, genState.Params); err != nil {
		panic(err)
	}
}

// ExportGenesis returns the module's exported genesis.
func ExportGenesis(ctx sdk.Context, k keeper.Keeper) *types.GenesisState {
	genesis := types.DefaultGenesis()
	genesis.Params = k.GetParams(ctx)

	genesis.ProposalList = k.GetAllProposal(ctx)
	genesis.ProposalCount = k.GetProposalCount(ctx)
	// Get all changelog
	changelog, found := k.GetChangelog(ctx)
	if found {
		genesis.Changelog = &changelog
	}
	genesis.AgentList = k.GetAllAgent(ctx)
	genesis.UsedSignatureList = k.GetAllUsedSignature(ctx)
	genesis.ProposalExpireList = k.GetAllProposalExpire(ctx)
	genesis.ChaosStorageSlotList = k.GetAllChaosStorageSlot(ctx)
	genesis.ChaosTxList = k.GetAllChaosTx(ctx)
	// this line is used by starport scaffolding # genesis/module/export

	return genesis
}
