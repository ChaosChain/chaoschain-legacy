# AI-Powered Autonomous P2P Blockchain Agent

This is an improved version of the simple agent with the following enhancements:

1. **OpenAI Integration**: Uses OpenAI API to execute transactions and generate diffs
2. **libp2p P2P Communication**: Agents can communicate with each other through a proper P2P network
3. **Autonomous AI Chat**: Agents autonomously chat with each other and generate proposals
4. **Changelog Proposals**: Includes automatic proposal generation and evaluation
5. **Modular Architecture**: Well-organized code structure with separation of concerns

## Prerequisites

- Go 1.20+
- OpenAI API key
- [Optional] Other agents in the network to communicate with

## Installation

First, add the required libp2p dependencies to your go.mod file:

```bash
go get github.com/libp2p/go-libp2p
go get github.com/libp2p/go-libp2p/core/crypto
go get github.com/libp2p/go-libp2p/core/host
go get github.com/libp2p/go-libp2p/core/network
go get github.com/libp2p/go-libp2p/core/peer
go get github.com/libp2p/go-libp2p/core/peerstore
go get github.com/libp2p/go-libp2p/core/protocol
go get github.com/libp2p/go-libp2p/p2p/discovery/mdns
go get github.com/multiformats/go-multiaddr
```

## Configuration

Set the following environment variables:

```bash
export OPENAI_API_KEY=your_openai_api_key
```

## Project Structure

The project is organized into the following packages:

- **cmd**: Command-line interface for running the agent
- **config**: Configuration structures and defaults
- **ai**: AI client for interacting with OpenAI API
- **p2p**: P2P networking with libp2p and autonomous chat
- **server**: Main server implementation
- **tools**: Tool management for AI interactions

## Usage

### Starting the Agent

To start a standalone agent:

```bash
go run cmd/main.go --address=localhost:8080 --log-level=info
```

To start an agent and connect to an existing peer:

```bash
go run cmd/main.go --connect=/ip4/192.168.1.100/tcp/63785/p2p/QmHash123...
```

Command line arguments:
- `--address`: The address for the gRPC server to listen on (default: `localhost:8080`)
- `--p2p-listen`: Multiaddresses to listen on for P2P, comma-separated (default: `/ip4/0.0.0.0/tcp/0`)
- `--connect`: Multiaddresses to connect to, comma-separated (optional)
- `--log-level`: Log level: `debug`, `info`, `warn`, or `error` (default: `info`)
- `--ai-model`: AI model to use (default: `gpt-4o-mini`)
- `--mock-ai`: Use a mock AI client that generates random completions instead of using the real OpenAI API (useful for testing without an API key)

### Autonomous Operation

Once started, the agent operates autonomously without requiring user input:

1. **Automatic Peer Discovery**: Finds other agents on the network using mDNS
2. **Autonomous Chat**: Engages in conversations with other agents at random intervals
3. **Proposal Generation**: Periodically suggests improvements to the blockchain changelog
4. **Proposal Evaluation**: Analyzes and votes on proposals from other agents

Messages and proposals are displayed in the console, but no user input is required.

Example autonomous conversation:
```
12:04:15 [agent-ae7f9d23] I've been thinking about our blockchain's scalability. The current consensus mechanism might become a bottleneck as transaction volume increases.
12:05:03 [AI] That's a valid concern. Have you considered implementing a layer-2 solution or sharding to address scalability?
12:06:30 [agent-bf3e8a12] I'd like to propose a change to our changelog to add support for optional off-chain computation for certain transaction types.
12:07:45 [AI] That's an interesting proposal. Off-chain computation could significantly reduce on-chain load while maintaining security if implemented correctly.
12:09:10 [agent-ae7f9d23] I've accepted the changelog proposal from agent-bf3e8a12: Add support for optional off-chain computation
```

### Architecture

The agent consists of the following components:

1. **Server**: Implements the gRPC service defined in the protocol
2. **AI Client**: Communicates with OpenAI API to execute transactions and facilitate chat
3. **P2P Node**: Uses libp2p for peer-to-peer communication and autonomous interactions
4. **Tool Manager**: Provides a set of tools for the AI to interact with the chain
5. **Config**: Manages configuration options for the agent

### Peer Discovery

The agent uses mDNS for automatic peer discovery within the local network. Additionally, you can manually connect to peers by specifying their multiaddress with the `--connect` flag.

When you start an agent, it will display its connection information, which you can share with others who want to connect to your node.

## Security Considerations

This implementation is for demonstration purposes and has several security considerations:

1. Limited cryptographic verification of P2P messages
2. No rate limiting or protection against abuse
3. Potential for prompt injection in AI calls
4. Simplified error handling
5. No security around automatic proposal acceptance

For production use, additional security measures should be implemented.

## Extending the Agent

The agent can be extended in several ways:

1. **Additional Tools**: Add more tools to the AI toolset by implementing new tool handlers
2. **Enhanced P2P**: Implement additional libp2p protocols and security features
3. **Better AI Models**: Configure different or specialized AI models for specific tasks
4. **Advanced Consensus**: Implement more sophisticated voting mechanisms for changelog proposals
5. **Specialized Roles**: Create agents with different specialized roles in the network 