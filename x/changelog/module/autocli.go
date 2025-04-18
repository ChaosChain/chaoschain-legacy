package changelog

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	modulev1 "github.com/chaoschain/chaos-exec/api/extval/changelog"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: modulev1.Query_ServiceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod: "ProposalAll",
					Use:       "list-proposal",
					Short:     "List all proposal",
				},
				{
					RpcMethod:      "Proposal",
					Use:            "show-proposal [id]",
					Short:          "Shows a proposal by id",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod: "Changelog",
					Use:       "show-changelog",
					Short:     "show changelog",
				},
				{
					RpcMethod: "AgentAll",
					Use:       "list-agent",
					Short:     "List all agent",
				},
				{
					RpcMethod:      "Agent",
					Use:            "show-agent [id]",
					Short:          "Shows a agent",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "validator"}},
				},
				{
					RpcMethod: "UsedSignatureAll",
					Use:       "list-used-signature",
					Short:     "List all used_signature",
				},
				{
					RpcMethod:      "UsedSignature",
					Use:            "show-used-signature [id]",
					Short:          "Shows a used_signature",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "signature"}},
				},
				{
					RpcMethod: "ProposalExpireAll",
					Use:       "list-proposal-expire",
					Short:     "List all proposal_expire",
				},
				{
					RpcMethod:      "ProposalExpire",
					Use:            "show-proposal-expire [id]",
					Short:          "Shows a proposal_expire",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "block"}},
				},
				{
					RpcMethod: "ChaosStorageSlotAll",
					Use:       "list-chaos-storage-slot",
					Short:     "List all chaos_storage_slot",
				},
				{
					RpcMethod:      "ChaosStorageSlot",
					Use:            "show-chaos-storage-slot [id]",
					Short:          "Shows a chaos_storage_slot",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "key"}},
				},
				{
					RpcMethod: "ChaosTxAll",
					Use:       "list-chaos-tx",
					Short:     "List all chaos_tx",
				},
				{
					RpcMethod:      "ChaosTx",
					Use:            "show-chaos-tx [id]",
					Short:          "Shows a chaos_tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "txid"}},
				},
				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              modulev1.Msg_ServiceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "CreateProposal",
					Use:            "create-proposal [proposer] [content] [expiration] [votes]",
					Short:          "Create proposal",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "proposer"}, {ProtoField: "content"}, {ProtoField: "expiration"}, {ProtoField: "votes"}},
				},
				{
					RpcMethod:      "VoteProposal",
					Use:            "vote-proposal [proposal_id] [vote]",
					Short:          "Send a vote-proposal tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "proposal_id"}, {ProtoField: "vote"}},
				},
				{
					RpcMethod:      "UpsertAgent",
					Use:            "upsert-agent [validator] [endpoint] [signature] [salt]",
					Short:          "Upsert agent",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "validator"}, {ProtoField: "endpoint"}, {ProtoField: "signature"}, {ProtoField: "salt"}},
				},
				{
					RpcMethod:      "SendChaosTx",
					Use:            "send-chaos-tx [content]",
					Short:          "Send a send_chaos_tx tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "content"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
