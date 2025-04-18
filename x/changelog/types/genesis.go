package types

import (
	"fmt"
)

// DefaultIndex is the default global index
const DefaultIndex uint64 = 1

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		ProposalList: []Proposal{},
		Changelog: &Changelog{
			Iterations: 0,
			Content:    "",
			Block:      0,
		},
		AgentList:            []Agent{},
		UsedSignatureList:    []UsedSignature{},
		ProposalExpireList:   []ProposalExpire{},
		ChaosStorageSlotList: []ChaosStorageSlot{},
		ChaosTxList:          []ChaosTx{},
		// this line is used by starport scaffolding # genesis/types/default
		Params: DefaultParams(),
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	// Check for duplicated ID in proposal
	proposalIdMap := make(map[uint64]bool)
	proposalCount := gs.GetProposalCount()
	for _, elem := range gs.ProposalList {
		if _, ok := proposalIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for proposal")
		}
		if elem.Id >= proposalCount {
			return fmt.Errorf("proposal id should be lower or equal than the last id")
		}
		proposalIdMap[elem.Id] = true
	}
	// Check for duplicated index in agent
	agentIndexMap := make(map[string]struct{})

	for _, elem := range gs.AgentList {
		index := string(AgentKey(elem.Validator))
		if _, ok := agentIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for agent")
		}
		agentIndexMap[index] = struct{}{}
	}
	// Check for duplicated index in usedSignature
	usedSignatureIndexMap := make(map[string]struct{})

	for _, elem := range gs.UsedSignatureList {
		index := string(UsedSignatureKey(elem.Signature))
		if _, ok := usedSignatureIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for usedSignature")
		}
		usedSignatureIndexMap[index] = struct{}{}
	}
	// Check for duplicated index in proposalExpire
	proposalExpireIndexMap := make(map[string]struct{})

	for _, elem := range gs.ProposalExpireList {
		index := string(ProposalExpireKey(elem.Block))
		if _, ok := proposalExpireIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for proposalExpire")
		}
		proposalExpireIndexMap[index] = struct{}{}
	}
	// Check for duplicated index in chaosStorageSlot
	chaosStorageSlotIndexMap := make(map[string]struct{})

	for _, elem := range gs.ChaosStorageSlotList {
		index := string(ChaosStorageSlotKey(elem.Key))
		if _, ok := chaosStorageSlotIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for chaosStorageSlot")
		}
		chaosStorageSlotIndexMap[index] = struct{}{}
	}
	// Check for duplicated index in chaosTx
	chaosTxIndexMap := make(map[string]struct{})

	for _, elem := range gs.ChaosTxList {
		index := string(ChaosTxKey(elem.Txid))
		if _, ok := chaosTxIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for chaosTx")
		}
		chaosTxIndexMap[index] = struct{}{}
	}
	// this line is used by starport scaffolding # genesis/types/validate

	return gs.Params.Validate()
}
