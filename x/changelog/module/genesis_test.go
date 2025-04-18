package changelog_test

import (
	"testing"

	keepertest "github.com/chaoschain/chaos-exec/testutil/keeper"
	"github.com/chaoschain/chaos-exec/testutil/nullify"
	changelog "github.com/chaoschain/chaos-exec/x/changelog/module"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		ProposalList: []types.Proposal{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		ProposalCount: 2,
		Changelog: &types.Changelog{
			Content:     "91",
			Iterations:  24,
			Block:       64,
			ProposalIds: []uint64{34},
		},
		AgentList: []types.Agent{
			{
				Validator: "0",
			},
			{
				Validator: "1",
			},
		},
		UsedSignatureList: []types.UsedSignature{
			{
				Signature: []byte{0},
			},
			{
				Signature: []byte{1},
			},
		},
		ProposalExpireList: []types.ProposalExpire{
			{
				Block: 0,
			},
			{
				Block: 1,
			},
		},
		ChaosStorageSlotList: []types.ChaosStorageSlot{
			{
				Key: "0",
			},
			{
				Key: "1",
			},
		},
		ChaosTxList: []types.ChaosTx{
			{
				Txid: "0",
			},
			{
				Txid: "1",
			},
		},
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.ChangelogKeeper(t)
	changelog.InitGenesis(ctx, k, genesisState)
	got := changelog.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	require.ElementsMatch(t, genesisState.ProposalList, got.ProposalList)
	require.Equal(t, genesisState.ProposalCount, got.ProposalCount)
	require.Equal(t, genesisState.Changelog, got.Changelog)
	require.ElementsMatch(t, genesisState.AgentList, got.AgentList)
	require.ElementsMatch(t, genesisState.UsedSignatureList, got.UsedSignatureList)
	require.ElementsMatch(t, genesisState.ProposalExpireList, got.ProposalExpireList)
	require.ElementsMatch(t, genesisState.ChaosStorageSlotList, got.ChaosStorageSlotList)
	require.ElementsMatch(t, genesisState.ChaosTxList, got.ChaosTxList)
	// this line is used by starport scaffolding # genesis/test/assert
}
