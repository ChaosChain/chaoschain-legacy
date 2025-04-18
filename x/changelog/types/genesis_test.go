package types_test

import (
	"testing"

	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/stretchr/testify/require"
)

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc: "valid genesis state",
			genState: &types.GenesisState{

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
					Content:     "83",
					Iterations:  58,
					Block:       19,
					ProposalIds: []uint64{22},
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
				// this line is used by starport scaffolding # types/genesis/validField
			},
			valid: true,
		},
		{
			desc: "duplicated proposal",
			genState: &types.GenesisState{
				ProposalList: []types.Proposal{
					{
						Id: 0,
					},
					{
						Id: 0,
					},
				},
			},
			valid: false,
		},
		{
			desc: "invalid proposal count",
			genState: &types.GenesisState{
				ProposalList: []types.Proposal{
					{
						Id: 1,
					},
				},
				ProposalCount: 0,
			},
			valid: false,
		},
		{
			desc: "duplicated agent",
			genState: &types.GenesisState{
				AgentList: []types.Agent{
					{
						Validator: "0",
					},
					{
						Validator: "0",
					},
				},
			},
			valid: false,
		},
		{
			desc: "duplicated usedSignature",
			genState: &types.GenesisState{
				UsedSignatureList: []types.UsedSignature{
					{
						Signature: []byte{0},
					},
					{
						Signature: []byte{0},
					},
				},
			},
			valid: false,
		},
		{
			desc: "duplicated proposalExpire",
			genState: &types.GenesisState{
				ProposalExpireList: []types.ProposalExpire{
					{
						Block: 0,
					},
					{
						Block: 0,
					},
				},
			},
			valid: false,
		},
		{
			desc: "duplicated chaosStorageSlot",
			genState: &types.GenesisState{
				ChaosStorageSlotList: []types.ChaosStorageSlot{
					{
						Key: "0",
					},
					{
						Key: "0",
					},
				},
			},
			valid: false,
		},
		{
			desc: "duplicated chaosTx",
			genState: &types.GenesisState{
				ChaosTxList: []types.ChaosTx{
					{
						Txid: "0",
					},
					{
						Txid: "0",
					},
				},
			},
			valid: false,
		},
		// this line is used by starport scaffolding # types/genesis/testcase
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
