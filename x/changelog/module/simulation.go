package changelog

import (
	"math/rand"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/chaoschain/chaos-exec/testutil/sample"
	changelogsimulation "github.com/chaoschain/chaos-exec/x/changelog/simulation"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

// avoid unused import issue
var (
	_ = changelogsimulation.FindAccount
	_ = rand.Rand{}
	_ = sample.AccAddress
	_ = sdk.AccAddress{}
	_ = simulation.MsgEntryKind
)

const (
	opWeightMsgCreateProposal = "op_weight_msg_proposal"
	// TODO: Determine the simulation weight value
	defaultWeightMsgCreateProposal int = 100

	opWeightMsgVoteProposal = "op_weight_msg_vote_proposal"
	// TODO: Determine the simulation weight value
	defaultWeightMsgVoteProposal int = 100

	opWeightMsgUpsertAgent = "op_weight_msg_agent"
	// TODO: Determine the simulation weight value
	defaultWeightMsgUpsertAgent int = 100

	opWeightMsgSendChaosTx = "op_weight_msg_send_chaos_tx"
	// TODO: Determine the simulation weight value
	defaultWeightMsgSendChaosTx int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	changelogGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		ProposalList: []types.Proposal{
			{
				Id:      0,
				Creator: sample.AccAddress(),
			},
			{
				Id:      1,
				Creator: sample.AccAddress(),
			},
		},
		ProposalCount: 2,
		AgentList: []types.Agent{
			{
				Creator:   sample.AccAddress(),
				Validator: "0",
			},
			{
				Creator:   sample.AccAddress(),
				Validator: "1",
			},
		},
		// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&changelogGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)

	var weightMsgCreateProposal int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateProposal, &weightMsgCreateProposal, nil,
		func(_ *rand.Rand) {
			weightMsgCreateProposal = defaultWeightMsgCreateProposal
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateProposal,
		changelogsimulation.SimulateMsgCreateProposal(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgVoteProposal int
	simState.AppParams.GetOrGenerate(opWeightMsgVoteProposal, &weightMsgVoteProposal, nil,
		func(_ *rand.Rand) {
			weightMsgVoteProposal = defaultWeightMsgVoteProposal
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgVoteProposal,
		changelogsimulation.SimulateMsgVoteProposal(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgUpsertAgent int
	simState.AppParams.GetOrGenerate(opWeightMsgUpsertAgent, &weightMsgUpsertAgent, nil,
		func(_ *rand.Rand) {
			weightMsgUpsertAgent = defaultWeightMsgUpsertAgent
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpsertAgent,
		changelogsimulation.SimulateMsgUpsertAgent(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgSendChaosTx int
	simState.AppParams.GetOrGenerate(opWeightMsgSendChaosTx, &weightMsgSendChaosTx, nil,
		func(_ *rand.Rand) {
			weightMsgSendChaosTx = defaultWeightMsgSendChaosTx
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgSendChaosTx,
		changelogsimulation.SimulateMsgSendChaosTx(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
		simulation.NewWeightedProposalMsg(
			opWeightMsgCreateProposal,
			defaultWeightMsgCreateProposal,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				changelogsimulation.SimulateMsgCreateProposal(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgVoteProposal,
			defaultWeightMsgVoteProposal,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				changelogsimulation.SimulateMsgVoteProposal(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgUpsertAgent,
			defaultWeightMsgUpsertAgent,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				changelogsimulation.SimulateMsgUpsertAgent(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgSendChaosTx,
			defaultWeightMsgSendChaosTx,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				changelogsimulation.SimulateMsgSendChaosTx(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
