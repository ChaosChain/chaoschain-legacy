# extval
**extval** is a blockchain built using Cosmos SDK and Tendermint and created with [Ignite CLI](https://ignite.com/cli).

## Changelog Module (`x/changelog`)

This module introduces a system for coordinating actions between on-chain state and off-chain agents, primarily associated with validators. It facilitates a novel execution model where AI agents can interpret governance decisions, interact with shared state, and drive network operations, with results immutably recorded on the blockchain.

**Important Note:** This module currently relies on a **fork of the Cosmos SDK**. This fork is necessary to expose the validator's private key signing interface (`ctx.PrivValidator()`) to the module's logic. This allows validator nodes to automatically sign proposals and votes based on instructions polled from their associated off-chain agent, a core feature of the agent interaction model.

### Core Concepts

*   **Proposal (`types.Proposal`)**: The fundamental unit of governance or action initiation.
    *   *Content*: An arbitrary string payload defining the purpose or data of the proposal. Its interpretation is context-dependent (governance decision, data update, etc.).
    *   *Expiration*: The block height at which the proposal voting period ends and processing occurs. Must be within a defined window (e.g., current\_height + 100).
    *   *Proposer*: The validator address initiating the proposal. The proposer must include their own valid vote within the initial `Votes` list upon creation.
    *   *Votes*: A list of `Vote` messages from participating validators.

*   **Vote (`types.Vote`)**: Represents a validator's stance on a specific proposal.
    *   *Validator*: The validator address casting the vote.
    *   *Status*: The vote outcome (YAY, NO, ABSTAIN - defined in `types.VoteStatus`).
    *   *Reason*: An optional string explaining the vote.
    *   *Salt*: A random `uint64` used in signature generation to ensure uniqueness, particularly for agent-driven signing.
    *   *Signature*: Cryptographic signature proving the vote originated from the specified validator and covers the proposal details, vote status, salt, and chain ID. Verified using `VerifyValidatorSignature`.

*   **Agent (`types.Agent`)**: An off-chain entity, typically run by a validator, responsible for reacting to on-chain events and executing specific tasks.
    *   *Validator*: The validator address this agent is associated with. Used as the key in the Agent store.
    *   *Endpoint*: A network address (e.g., URL) where the agent can be reached for notifications and potentially task execution requests (like Chaos Txs).
    *   *Registration*: Managed via `MsgUpsertAgent`, requiring a validator signature over the Agent details, chain ID, and a salt to prove ownership and prevent replays.

*   **Changelog (`types.Changelog`)**: A unique, singleton state variable acting as a cumulative record of successful proposals.
    *   *Content*: A string formed by concatenating the `Content` fields of all proposals that have successfully passed quorum. This serves as an evolving log or shared context for agents.
    *   *Iterations*: A counter incremented each time a proposal successfully updates the changelog.
    *   *Block*: The block height of the most recent update.
    *   *ProposalIds*: A list storing the IDs of all proposals that have contributed to the current `Content`.

*   **Chaos Tx (`types.ChaosTx`)**: Represents the outcome of an agent-executed task triggered by `MsgSendChaosTx`.
    *   *Txid*: A unique identifier generated from the sender, content hash, and block height of the `MsgSendChaosTx`.
    *   *Diff*: A list of `ChaosTxDiffEntry` items returned by the agent, detailing the state changes resulting from the execution.

*   **ChaosStorageSlot (`types.ChaosStorageSlot`)**: A dedicated on-chain key-value store.
    *   *Purpose*: Designed as a shared, mutable "scratchpad" or memory space for agents. Agents read from and write to this store during Chaos Tx execution to coordinate or maintain state relevant to their tasks.
    *   *Structure*: Simple `string key` and `string value`. Accessed via `keeper.Set/Get/ReadChaosStorageSlot`.

*   **ChaosTxDiffEntry (`types.ChaosTxDiffEntry`)**: A single key-value pair representing a change within the `ChaosStorageSlot` store, as reported by an agent in the `ChaosTx.Diff`.

*   **UsedSignature (`types.UsedSignature`)**: A security mechanism. Stores the signatures used in successful `MsgCreateProposal`, `MsgVoteProposal`, and `MsgUpsertAgent` messages to prevent malicious replay attacks. Stored by signature bytes.

### Workflow & Agent Interaction

The module orchestrates interactions between validators, the blockchain state, and off-chain agents:

1.  **Proposal Lifecycle**:
    *   *Creation*: Initiated by `MsgCreateProposal`. The message must include the proposer's own vote (`types.Vote`). The keeper verifies the signature (`VerifyValidatorSignature`), checks expiration constraints, stores the proposal (`AppendProposal`), marks the proposer's signature as used (`SetUsedSignature`), and notifies agents (`agentClient.ReactProposal`).
    *   *Agent-Driven Creation (Optional)*: An agent can signal its desire to create a proposal via `agentClient.PollProposal` (checked in `BeginBlocker`). The validator node automatically signs a YAY vote with a salt (`ctx.PrivValidator().SignBytes`) and sends the signed data back (`ReceiveSignedProposal`). The agent then constructs and broadcasts the `MsgCreateProposal`.
    *   *Voting*: Validators submit `MsgVoteProposal`. The keeper validates the proposal exists, hasn't expired, the validator hasn't already voted, verifies the signature (`VerifyValidatorSignature`), marks the signature as used (`SetUsedSignature`), appends the vote (`AppendVote`), and notifies agents (`agentClient.ReactVote`).
    *   *Agent-Driven Voting (Optional)*: An agent dictates votes via `agentClient.PollVote` (checked in `BeginBlocker`). The node signs the specified vote status/reason with a salt and sends the signed vote back (`ReceiveSignedVote`). The agent constructs and broadcasts `MsgVoteProposal`.
    *   *Expiration & Processing (`EndBlocker`)*: The `EndBlockProcessProposals` function iterates through proposals expiring at the current block height (`GetProposalExpire`). For each, it calls `ProcessProposal`.
    *   *Quorum Check (`ProcessProposal` -> `VerifyProposalQuorum`)*: Calculates the total voting power (`stakingKeeper.GetLastTotalPower`), sums the power of 'YAY' votes (`yayPower`), and sums the power of 'ABSTAIN'/'UNSPECIFIED' votes (`abstainPower`). A proposal passes if `yayPower` is greater than or equal to `(totalPower - abstainPower) * 2 / 3`.
    *   *Success (`ProcessProposal` -> `HandleSuccessfulProposal`)*: If quorum is met, the `proposal.Content` is appended to the singleton `Changelog.Content`. `Changelog.Iterations`, `Changelog.Block`, and `Changelog.ProposalIds` are updated. The updated `Changelog` is saved (`SetChangelog`). Agents are notified (`agentClient.ReactUpdateChangelog`).

2.  **Agent Management**:
    *   *Registration/Update*: Validators use `MsgUpsertAgent`, providing their validator address, desired endpoint, a salt, and a signature over these details. The keeper verifies the signature (`VerifyValidatorSignature`), marks it as used (`SetUsedSignature`), and saves the agent details (`SetAgent`).
    *   *Endpoint Synchronization (`BeginBlocker`)*: `BeginBlockInitializeAgentClient` ensures the validator node's internal `agentClient` is initialized and points to the endpoint currently registered on-chain for that validator (`GetAgent`, `agentClient.SetNewEndpoint`).

3.  **Chaos Tx Execution**:
    *   *Trigger*: A user or agent submits `MsgSendChaosTx` with an application-specific `content` string.
    *   *Relay*: The keeper (`msgServer.SendChaosTx`) calculates a `txid` and calls `agentClient.ExecuteChaosTx`, passing the `content`, block height, and creator address to the registered agent(s).
    *   *Agent Execution*: The off-chain agent receives the `ExecuteChaosTx` call. Its internal logic (potentially AI) performs the following:
        1.  Reads necessary context, likely including the current `Changelog.Content` and relevant entries from `ChaosStorageSlot` (using node queries).
        2.  Interprets the `content` based on its programming and the context read.
        3.  Performs actions or calculations.
        4.  Determines the resulting state changes, specifically the new key-value pairs for affected `ChaosStorageSlot` entries.
        5.  Formats these changes as a list of `ChaosTxDiffEntry` (the `diff`).
    *   *State Update & Recording*: The agent returns the `diff` to the keeper. The keeper then **iterates through the `diff` and applies each `ChaosTxDiffEntry`** to the on-chain state by calling `k.SetChaosStorageSlot(ctx, types.ChaosStorageSlot{Key: entry.Key, Value: entry.Value})`. Finally, it stores the `ChaosTx` record (containing the `txid` and the `diff`) using `k.SetChaosTx`.

### AI Agent Execution Model

This module provides the building blocks for a system where off-chain AI agents can coordinate and execute complex tasks guided by on-chain governance and state:

*   **Evolving Directives (`Changelog`)**: Governance proposals passing quorum effectively append instructions or context to the global `Changelog.Content`. Agents read this to understand current goals or operational parameters.
*   **Shared Workspace (`ChaosStorageSlot`)**: Agents use this key-value store to read shared inputs, write intermediate results, or update persistent state variables relevant to their collective task(s). This allows for coordination without direct agent-to-agent communication.
*   **Execution Cycles (`MsgSendChaosTx` -> `ExecuteChaosTx`)**: These messages act as clock ticks or triggers, prompting agents to perform a cycle: read context (`Changelog`), read/write shared state (`ChaosStorageSlot`), execute logic, and report results (`diff`).
*   **Verifiable History**: All inputs (successful `Proposal.Content` in `Changelog`), triggers (`MsgSendChaosTx`), and outputs (`ChaosTx` records containing the agent-reported `diff`) are immutably stored on the blockchain, providing transparency and auditability.

### Chaos Tx Sequence Diagram

```mermaid
sequenceDiagram
    participant User/Agent_A as Submitter
    participant Node (x/changelog Keeper)
    participant Agent_B as Executor

    Submitter->>+Node: MsgSendChaosTx(content)
    Node->>Node: Generate Txid
    Node->>+Agent_B: ExecuteChaosTx(content, block, creator)
    Note over Agent_B: Read Changelog.Content (via Node query)
    Note over Agent_B: Read relevant ChaosStorageSlot entries (via Node query)
    Note over Agent_B: Process 'content' + state (AI/Business Logic)
    Note over Agent_B: Determine resulting ChaosStorageSlot changes (diff)
    Agent_B-->>-Node: Return diff (list<ChaosTxDiffEntry>)
    Node->>Node: Loop through diff:\nApply each entry via SetChaosStorageSlot(key, value)
    Node->>Node: Store ChaosTx { txid, diff }
    Node-->>-Submitter: MsgSendChaosTxResponse(txid)
```

### Module State

The `x/changelog` module utilizes the Cosmos SDK's KVStore and manages state under distinct prefixes:

*   `ProposalKeyPrefix`: Stores `types.Proposal` objects, keyed by `uint64` proposal ID.
*   `ProposalExpireKeyPrefix`: Stores `types.ProposalExpire` objects (containing lists of proposal IDs), keyed by `uint64` block height. Used for efficient lookup in `EndBlocker`.
*   `AgentKeyPrefix`: Stores `types.Agent` objects, keyed by the Bech32 validator address string.
*   `ChangelogKey`: A singleton key storing the single `types.Changelog` object.
*   `UsedSignatureKeyPrefix`: Stores `types.UsedSignature` objects, keyed by the signature bytes.
*   `ChaosTxKeyPrefix`: Stores `types.ChaosTx` objects, keyed by the `txid` string.
*   `ChaosStorageSlotKeyPrefix`: Stores `types.ChaosStorageSlot` objects, keyed by the user-defined `key` string.
*   `ParamsKey`: A singleton key storing the module's parameters (`types.Params`).

## Get started

```
ignite chain serve
```
