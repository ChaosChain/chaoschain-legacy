package p2p

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"sync"
	"time"

	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/ai"
	"github.com/google/uuid"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
	"github.com/libp2p/go-libp2p/core/protocol"
	mdns "github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/multiformats/go-multiaddr"
)

const (
	// Protocol ID for agent communications
	protocolID           = "/extval/agent/1.0.0"
	chatProtocolID       = "/extval/agent/chat/1.0.0"
	mdnsServiceTag       = "extval-agent"
	defaultRollingLogCap = 100

	// Autonomous chat settings
	minChatInterval     = 30 * time.Second  // Minimum time between autonomous messages
	maxChatInterval     = 120 * time.Second // Maximum time between autonomous messages
	proposalProbability = 0.3               // Probability of generating a proposal in an autonomous chat (30%)
)

// Node represents a node in the P2P network
type Node struct {
	nodeID         string
	host           host.Host
	aiClient       ai.AIClient
	peers          map[string]peer.ID
	peersLock      sync.RWMutex
	messageQueue   chan *Message
	handlers       map[string]MessageHandler
	handlersLock   sync.RWMutex
	discovery      mdns.Service
	shutdownCh     chan struct{}
	rollingChatLog []*ChatMessage
	chatLogLock    sync.RWMutex

	// For autonomous chat
	autonomousChatCtx    context.Context
	autonomousChatCancel context.CancelFunc
	changelog            string
}

// ChatMessage represents a message in the AI chat
type ChatMessage struct {
	NodeID      string    `json:"node_id"`
	Content     string    `json:"content"`
	Timestamp   time.Time `json:"timestamp"`
	IsAIMessage bool      `json:"is_ai_message"`
}

// Message represents a message in the P2P network
type Message struct {
	ID          string                 `json:"id"`
	Sender      string                 `json:"sender"`
	Recipient   string                 `json:"recipient"`
	Type        string                 `json:"type"`
	Content     map[string]interface{} `json:"content"`
	Timestamp   int64                  `json:"timestamp"`
	SequenceNum int64                  `json:"sequence_num"`
}

// MessageHandler is a function that handles P2P messages
type MessageHandler func(ctx context.Context, msg *Message) error

// mdnsNotifee implements the mdns.Notifee interface
type mdnsNotifee struct {
	node *Node
}

// HandlePeerFound is called when mdns discovers a peer
func (n *mdnsNotifee) HandlePeerFound(pi peer.AddrInfo) {
	if n.node != nil {
		n.node.HandlePeerFound(pi)
	}
}

// New creates a new P2P node
func New(ctx context.Context, nodeID string, aiClient ai.AIClient, listenAddrs []string) (*Node, error) {
	// Generate a key pair for this host
	priv, _, err := crypto.GenerateKeyPair(
		crypto.Ed25519, // Type of key
		-1,             // Length of key (default for Ed25519)
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	// Create multiaddresses to listen on
	addresses := make([]multiaddr.Multiaddr, 0, len(listenAddrs))
	for _, addr := range listenAddrs {
		ma, err := multiaddr.NewMultiaddr(addr)
		if err != nil {
			return nil, fmt.Errorf("invalid listen address %s: %w", addr, err)
		}
		addresses = append(addresses, ma)
	}

	// Create a new libp2p Host
	h, err := libp2p.New(
		libp2p.ListenAddrs(addresses...),
		libp2p.Identity(priv),
		libp2p.NATPortMap(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create host: %w", err)
	}

	slog.Info("P2P node created", "id", h.ID().String(), "addresses", h.Addrs())

	autonomousChatCtx, autonomousChatCancel := context.WithCancel(context.Background())

	// Create a new P2P node
	node := &Node{
		nodeID:               nodeID,
		host:                 h,
		aiClient:             aiClient,
		peers:                make(map[string]peer.ID),
		messageQueue:         make(chan *Message, 100),
		handlers:             make(map[string]MessageHandler),
		shutdownCh:           make(chan struct{}),
		rollingChatLog:       make([]*ChatMessage, 0, defaultRollingLogCap),
		autonomousChatCtx:    autonomousChatCtx,
		autonomousChatCancel: autonomousChatCancel,
	}

	// Set up stream handler for agent protocol
	h.SetStreamHandler(protocol.ID(protocolID), node.handleStream)

	// Set up a separate stream handler for the chat protocol
	h.SetStreamHandler(protocol.ID(chatProtocolID), node.handleChatStream)

	// Configure mDNS service for peer discovery
	notifee := &mdnsNotifee{node: node}
	discovery := mdns.NewMdnsService(h, mdnsServiceTag, notifee)

	node.discovery = discovery

	slog.Info("mDNS service started", "service_tag", mdnsServiceTag)

	return node, nil
}

// Start starts the P2P node
func (n *Node) Start(ctx context.Context) {
	go n.processMessages(ctx)
	go n.startAutonomousChat(n.autonomousChatCtx)
}

// Stop stops the P2P node
func (n *Node) Stop() {
	// Cancel autonomous chat
	if n.autonomousChatCancel != nil {
		n.autonomousChatCancel()
	}

	// Close the discovery service
	if n.discovery != nil {
		n.discovery.Close()
	}

	// Close the libp2p host
	if n.host != nil {
		n.host.Close()
	}

	close(n.shutdownCh)
}

// SetChangelog sets the current changelog for the node
func (n *Node) SetChangelog(changelog string) {
	n.changelog = changelog
}

// startAutonomousChat starts an autonomous chat loop
func (n *Node) startAutonomousChat(ctx context.Context) {
	// Wait a bit before starting to chat, giving time for peer discovery
	initialDelay := 15 * time.Second
	slog.Info("Autonomous chat will start in", "delay", initialDelay)
	time.Sleep(initialDelay)

	// Start the chat loop
	for {
		// Check if we should exit
		select {
		case <-ctx.Done():
			slog.Info("Autonomous chat stopping due to context cancellation")
			return
		default:
			// Continue
		}

		// Check if we have peers to chat with
		if n.countPeers() == 0 {
			slog.Info("No peers connected, waiting before trying to chat...")
			time.Sleep(10 * time.Second)
			continue
		}

		// Generate and send an autonomous message
		err := n.generateAndSendAutonomousMessage(ctx)
		if err != nil {
			slog.Error("Failed to generate autonomous message", "error", err)
		}

		// Random interval before next message
		interval := time.Duration(rand.Int63n(int64(maxChatInterval-minChatInterval))) + minChatInterval
		slog.Info("Waiting before next autonomous message", "interval", interval)
		time.Sleep(interval)
	}
}

// generateAndSendAutonomousMessage generates and sends an autonomous chat message
func (n *Node) generateAndSendAutonomousMessage(ctx context.Context) error {
	// Decide whether to generate a proposal or a regular message
	shouldGenerateProposal := rand.Float64() < proposalProbability

	var prompt string
	if shouldGenerateProposal && n.changelog != "" {
		prompt = fmt.Sprintf(`You are an agent in a blockchain P2P network. Look at the recent conversation and the current changelog, then suggest a meaningful improvement to the changelog as a proposal.

Current changelog:
%s

Generate a message suggesting an improvement to this changelog. Your message should be conversational and explain why this change would be beneficial.`, n.changelog)
	} else {
		prompt = "You are an agent in a blockchain P2P network. Look at the recent conversation and generate a thoughtful message to continue the discussion. If there isn't much conversation yet, start a relevant blockchain-related topic."
	}

	messages := []ai.Message{
		{
			Role:    "system",
			Content: prompt,
		},
	}

	// Add recent chat history for context
	chatHistory := n.getRecentChatHistory(5)
	for _, msg := range chatHistory {
		role := "assistant"
		if !msg.IsAIMessage {
			role = "user"
		}
		messages = append(messages, ai.Message{
			Role:    role,
			Content: fmt.Sprintf("%s: %s", msg.NodeID, msg.Content),
		})
	}

	// Send the completion request to the AI
	completion, err := n.aiClient.CreateCompletion(ctx, messages, nil)
	if err != nil {
		return fmt.Errorf("failed to generate autonomous message: %w", err)
	}

	if len(completion.Choices) == 0 {
		return fmt.Errorf("no choices in AI response for autonomous message")
	}

	content := completion.Choices[0].Message.Content

	// Create and send the message
	return n.SendChatMessage(ctx, content)
}

// AddPeer adds a peer address to the peerstore
func (n *Node) AddPeer(addrInfo peer.AddrInfo) {
	// Add the peer to our peerstore with permanent TTL
	n.host.Peerstore().AddAddrs(addrInfo.ID, addrInfo.Addrs, peerstore.PermanentAddrTTL)

	n.peersLock.Lock()
	n.peers[addrInfo.ID.String()] = addrInfo.ID
	n.peersLock.Unlock()

	slog.Info("Added peer to P2P network", "node", n.nodeID, "peer", addrInfo.ID.String())
}

// countPeers returns the number of connected peers
func (n *Node) countPeers() int {
	n.peersLock.RLock()
	defer n.peersLock.RUnlock()
	return len(n.peers)
}

// RemovePeer removes a peer from the P2P network
func (n *Node) RemovePeer(peerID string) {
	n.peersLock.Lock()
	defer n.peersLock.Unlock()

	if id, exists := n.peers[peerID]; exists {
		delete(n.peers, peerID)
		// Remove from peerstore
		n.host.Peerstore().RemovePeer(id)
		slog.Info("Removed peer from P2P network", "node", n.nodeID, "peer", peerID)
	}
}

// RegisterHandler registers a handler for a specific message type
func (n *Node) RegisterHandler(messageType string, handler MessageHandler) {
	n.handlersLock.Lock()
	defer n.handlersLock.Unlock()
	n.handlers[messageType] = handler
}

// SendMessage sends a message to a peer
func (n *Node) SendMessage(ctx context.Context, peerID, messageType string, content map[string]interface{}) error {
	n.peersLock.RLock()
	id, exists := n.peers[peerID]
	n.peersLock.RUnlock()

	if !exists {
		return fmt.Errorf("peer not found: %s", peerID)
	}

	// Create a new stream to the peer
	stream, err := n.host.NewStream(ctx, id, protocol.ID(protocolID))
	if err != nil {
		return fmt.Errorf("failed to create stream to peer: %w", err)
	}
	defer stream.Close()

	// Create the message
	msg := &Message{
		ID:          uuid.New().String(),
		Sender:      n.nodeID,
		Recipient:   peerID,
		Type:        messageType,
		Content:     content,
		Timestamp:   time.Now().UnixNano(),
		SequenceNum: time.Now().UnixNano(),
	}

	// Encode and send the message
	encoder := json.NewEncoder(stream)
	err = encoder.Encode(msg)
	if err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}

	slog.Info("Sent message to peer", "type", messageType, "recipient", peerID)
	return nil
}

// handleStream handles incoming streams
func (n *Node) handleStream(stream network.Stream) {
	// Read the message from the stream
	decoder := json.NewDecoder(stream)
	var msg Message
	err := decoder.Decode(&msg)
	if err != nil {
		if err != io.EOF {
			slog.Error("Failed to decode message", "error", err)
		}
		stream.Reset()
		return
	}
	stream.Close()

	// Queue the message for processing
	n.messageQueue <- &msg
}

// processMessages processes messages from the queue
func (n *Node) processMessages(ctx context.Context) {
	for {
		select {
		case <-n.shutdownCh:
			return
		case <-ctx.Done():
			return
		case msg := <-n.messageQueue:
			// Handle the message
			n.handlersLock.RLock()
			handler, exists := n.handlers[msg.Type]
			n.handlersLock.RUnlock()

			if exists {
				err := handler(ctx, msg)
				if err != nil {
					slog.Error("Failed to handle message", "type", msg.Type, "error", err)
				}
			} else {
				slog.Warn("No handler for message type", "type", msg.Type)
			}
		}
	}
}

// SendChatMessage sends a chat message to all peers
func (n *Node) SendChatMessage(ctx context.Context, content string) error {
	// Create a chat message
	chatMsg := &ChatMessage{
		NodeID:      n.nodeID,
		Content:     content,
		Timestamp:   time.Now(),
		IsAIMessage: false,
	}

	// Add to our chat log
	n.addToChatLog(chatMsg)

	// Log the message
	timeStr := chatMsg.Timestamp.Format("15:04:05")
	fmt.Printf("%s [%s] %s\n", timeStr, chatMsg.NodeID, chatMsg.Content)

	// Send to all peers
	n.peersLock.RLock()
	peerIds := make([]peer.ID, 0, len(n.peers))
	for _, id := range n.peers {
		peerIds = append(peerIds, id)
	}
	n.peersLock.RUnlock()

	for _, id := range peerIds {
		// Create a new stream to the peer
		stream, err := n.host.NewStream(ctx, id, protocol.ID(chatProtocolID))
		if err != nil {
			slog.Error("Failed to create stream to peer for chat", "peer", id.String(), "error", err)
			continue
		}

		// Encode and send the message
		encoder := json.NewEncoder(stream)
		err = encoder.Encode(chatMsg)
		if err != nil {
			slog.Error("Failed to encode chat message", "peer", id.String(), "error", err)
			stream.Reset()
			continue
		}
		stream.Close()
	}

	// Generate AI response
	go n.generateAIChatResponse(ctx, content)

	return nil
}

// generateAIChatResponse generates an AI response to a chat message
func (n *Node) generateAIChatResponse(ctx context.Context, userMessage string) {
	// Use a system prompt for the AI
	messages := []ai.Message{
		{
			Role:    "system",
			Content: "You are a helpful assistant in a blockchain P2P network. Your responses should be concise and helpful. You can discuss blockchain concepts, assist with queries about the system, or engage in casual conversation.",
		},
	}

	// Add recent chat history for context
	chatHistory := n.getRecentChatHistory(5)
	for _, msg := range chatHistory {
		role := "assistant"
		if !msg.IsAIMessage {
			role = "user"
		}
		messages = append(messages, ai.Message{
			Role:    role,
			Content: fmt.Sprintf("%s: %s", msg.NodeID, msg.Content),
		})
	}

	// Add the current user message
	messages = append(messages, ai.Message{
		Role:    "user",
		Content: fmt.Sprintf("%s: %s", n.nodeID, userMessage),
	})

	// Send the completion request to the AI
	completion, err := n.aiClient.CreateCompletion(ctx, messages, nil)
	if err != nil {
		slog.Error("Failed to generate AI chat response", "error", err)
		return
	}

	if len(completion.Choices) == 0 {
		slog.Error("No choices in AI response")
		return
	}

	aiContent := completion.Choices[0].Message.Content

	// Create a chat message for the AI response
	aiMsg := &ChatMessage{
		NodeID:      "AI",
		Content:     aiContent,
		Timestamp:   time.Now(),
		IsAIMessage: true,
	}

	// Add to our chat log
	n.addToChatLog(aiMsg)

	// Log the AI message
	timeStr := aiMsg.Timestamp.Format("15:04:05")
	fmt.Printf("%s [AI] %s\n", timeStr, aiMsg.Content)

	// Broadcast the AI response to all peers
	n.broadcastAIChatResponse(ctx, aiMsg)
}

// broadcastAIChatResponse broadcasts an AI response to all peers
func (n *Node) broadcastAIChatResponse(ctx context.Context, aiMsg *ChatMessage) {
	n.peersLock.RLock()
	peerIds := make([]peer.ID, 0, len(n.peers))
	for _, id := range n.peers {
		peerIds = append(peerIds, id)
	}
	n.peersLock.RUnlock()

	for _, id := range peerIds {
		// Create a new stream to the peer
		stream, err := n.host.NewStream(ctx, id, protocol.ID(chatProtocolID))
		if err != nil {
			slog.Error("Failed to create stream to peer for AI chat", "peer", id.String(), "error", err)
			continue
		}

		// Encode and send the message
		encoder := json.NewEncoder(stream)
		err = encoder.Encode(aiMsg)
		if err != nil {
			slog.Error("Failed to encode AI chat message", "peer", id.String(), "error", err)
			stream.Reset()
			continue
		}
		stream.Close()
	}
}

// handleChatStream handles incoming chat streams
func (n *Node) handleChatStream(stream network.Stream) {
	// Read the message from the stream
	decoder := json.NewDecoder(stream)
	var msg ChatMessage
	err := decoder.Decode(&msg)
	if err != nil {
		if err != io.EOF {
			slog.Error("Failed to decode chat message", "error", err)
		}
		stream.Reset()
		return
	}
	stream.Close()

	// Add to our chat log
	n.addToChatLog(&msg)

	// Print the chat message
	timeStr := msg.Timestamp.Format("15:04:05")
	prefix := "[AI]"
	if !msg.IsAIMessage {
		prefix = fmt.Sprintf("[%s]", msg.NodeID)
	}
	fmt.Printf("%s %s %s\n", timeStr, prefix, msg.Content)
}

// addToChatLog adds a message to the rolling chat log
func (n *Node) addToChatLog(msg *ChatMessage) {
	n.chatLogLock.Lock()
	defer n.chatLogLock.Unlock()

	// Add the message to the log
	n.rollingChatLog = append(n.rollingChatLog, msg)

	// If we've exceeded capacity, remove oldest messages
	if len(n.rollingChatLog) > defaultRollingLogCap {
		n.rollingChatLog = n.rollingChatLog[len(n.rollingChatLog)-defaultRollingLogCap:]
	}
}

// getRecentChatHistory returns the most recent chat messages
func (n *Node) getRecentChatHistory(count int) []*ChatMessage {
	n.chatLogLock.RLock()
	defer n.chatLogLock.RUnlock()

	if count >= len(n.rollingChatLog) {
		// Return a copy of the whole log
		result := make([]*ChatMessage, len(n.rollingChatLog))
		copy(result, n.rollingChatLog)
		return result
	}

	// Return the most recent 'count' messages
	startIdx := len(n.rollingChatLog) - count
	result := make([]*ChatMessage, count)
	copy(result, n.rollingChatLog[startIdx:])
	return result
}

// GetChatHistory returns a copy of the entire chat history
func (n *Node) GetChatHistory() []*ChatMessage {
	return n.getRecentChatHistory(defaultRollingLogCap)
}

// HandlePeerFound is called when a peer is found via mDNS
func (n *Node) HandlePeerFound(info peer.AddrInfo) {
	// Skip if this is our own peer ID
	if info.ID == n.host.ID() {
		return
	}

	slog.Info("Discovered peer via mDNS", "peer", info.ID.String())
	n.AddPeer(info)
}

// GetPeerIDs returns a list of all connected peer IDs
func (n *Node) GetPeerIDs() []string {
	n.peersLock.RLock()
	defer n.peersLock.RUnlock()

	peerIDs := make([]string, 0, len(n.peers))
	for id := range n.peers {
		peerIDs = append(peerIDs, id)
	}
	return peerIDs
}

// GetConnectionInfo returns information about the P2P connection
func (n *Node) GetConnectionInfo() map[string]interface{} {
	hostAddrs := n.host.Addrs()
	addrs := make([]string, len(hostAddrs))
	for i, addr := range hostAddrs {
		addrs[i] = addr.String()
	}

	return map[string]interface{}{
		"node_id":   n.nodeID,
		"peer_id":   n.host.ID().String(),
		"addresses": addrs,
		"status":    "connected",
	}
}

// ConnectToPeer connects to a peer given a multiaddress string
func (n *Node) ConnectToPeer(ctx context.Context, addrStr string) error {
	// Parse the multiaddress
	addr, err := multiaddr.NewMultiaddr(addrStr)
	if err != nil {
		return fmt.Errorf("invalid multiaddress: %w", err)
	}

	// Extract the peer ID from the multiaddress
	info, err := peer.AddrInfoFromP2pAddr(addr)
	if err != nil {
		return fmt.Errorf("failed to extract peer info: %w", err)
	}

	// Skip if this is our own peer ID
	if info.ID == n.host.ID() {
		return fmt.Errorf("cannot connect to self")
	}

	// Add the peer to our peerstore
	n.AddPeer(*info)

	// Connect to the peer
	if err := n.host.Connect(ctx, *info); err != nil {
		return fmt.Errorf("failed to connect to peer: %w", err)
	}

	slog.Info("Successfully connected to peer", "peer", info.ID.String())
	return nil
}

// GetPeerID returns the node's peer ID as a string
func (n *Node) GetPeerID() string {
	return n.host.ID().String()
}
