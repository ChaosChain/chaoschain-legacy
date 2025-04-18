package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"

	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/ai"
	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/p2p"
	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/tools"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	defaultAIModel = "gpt-4o"
)

// ValidatorConn represents a connection to a validator
type ValidatorConn struct {
	chainID       string
	validator     string
	changelog     string
	storageStream types.AgentService_SetupStorageReadStreamServer

	storageRequests     map[uint64]chan string
	storageRequestsLock sync.Mutex
	nextRequestID       uint64
}

// NewValidatorConn creates a new validator connection
func NewValidatorConn(chainID, validator, changelog string, stream types.AgentService_SetupStorageReadStreamServer) *ValidatorConn {
	return &ValidatorConn{
		chainID:         chainID,
		validator:       validator,
		changelog:       changelog,
		storageStream:   stream,
		storageRequests: make(map[uint64]chan string),
	}
}

// GetStorageValue synchronously retrieves a value from storage by key
func (vc *ValidatorConn) GetStorageValue(ctx context.Context, key string) (string, error) {
	// Create a response channel and register it
	responseChan := make(chan string, 1)

	vc.storageRequestsLock.Lock()
	requestID := vc.nextRequestID
	vc.nextRequestID++
	vc.storageRequests[requestID] = responseChan
	vc.storageRequestsLock.Unlock()

	// Send the request
	if err := vc.storageStream.Send(&types.StorageReadRequest{
		Id:  requestID,
		Key: key,
	}); err != nil {
		vc.storageRequestsLock.Lock()
		delete(vc.storageRequests, requestID)
		vc.storageRequestsLock.Unlock()
		return "", err
	}

	// Wait for response or context cancellation
	select {
	case value := <-responseChan:
		return value, nil
	case <-ctx.Done():
		vc.storageRequestsLock.Lock()
		delete(vc.storageRequests, requestID)
		vc.storageRequestsLock.Unlock()
		return "", ctx.Err()
	}
}

// HandleStorageResponse processes an incoming storage read response
func (vc *ValidatorConn) HandleStorageResponse(req *types.StorageReadResponse) {
	vc.storageRequestsLock.Lock()
	responseChan, exists := vc.storageRequests[req.Id]
	vc.storageRequestsLock.Unlock()

	if exists {
		select {
		case responseChan <- req.Value:
			// Value delivered
		default:
			slog.Error("storage read channel buffer full or closed", "request_id", req.Id)
		}

		vc.storageRequestsLock.Lock()
		delete(vc.storageRequests, req.Id)
		vc.storageRequestsLock.Unlock()
	}
}

// UpdateChangelog updates the changelog for this validator connection
func (vc *ValidatorConn) UpdateChangelog(changelog string) {
	vc.changelog = changelog
}

// GetChangelog returns the current changelog
func (vc *ValidatorConn) GetChangelog() string {
	return vc.changelog
}

// Server represents the agent server
type Server struct {
	types.UnimplementedAgentServiceServer

	mu            sync.RWMutex
	isInitialized bool

	validators     map[string]*ValidatorConn // key: chainID+validator
	validatorsLock sync.RWMutex

	aiClient ai.AIClient
	p2pNode  *p2p.Node

	toolManager *tools.Manager
	grpcServer  *grpc.Server
}

// ServerOptions represents options for configuring the server
type ServerOptions struct {
	AIModel        string
	MockAI         bool
	P2PListenAddrs []string
}

// DefaultServerOptions returns default server options
func DefaultServerOptions() *ServerOptions {
	return &ServerOptions{
		AIModel:        defaultAIModel,
		MockAI:         false,
		P2PListenAddrs: []string{"/ip4/0.0.0.0/tcp/0"},
	}
}

// NewServer creates a new server
func NewServer(ctx context.Context, options *ServerOptions) (*Server, error) {
	if options == nil {
		options = DefaultServerOptions()
	}

	// Create the appropriate AI client (real or mock)
	var aiClient ai.AIClient
	var err error

	if options.MockAI {
		// Use mock AI client
		slog.Info("Using mock AI client", "model", options.AIModel)
		aiClient = ai.NewMockClient(options.AIModel)
	} else {
		// Use real AI client
		aiClient, err = ai.NewClient(options.AIModel)
		if err != nil {
			return nil, fmt.Errorf("failed to create AI client: %w", err)
		}
	}

	server := &Server{
		validators: make(map[string]*ValidatorConn),
		aiClient:   aiClient,
	}

	// Create P2P node with unique node ID
	nodeID := fmt.Sprintf("agent-%s", uuid.Must(uuid.NewRandom()).String())
	p2pNode, err := p2p.New(ctx, nodeID, aiClient, options.P2PListenAddrs)
	if err != nil {
		return nil, fmt.Errorf("failed to create P2P node: %w", err)
	}
	server.p2pNode = p2pNode

	// Register P2P message handlers
	server.registerP2PHandlers()

	return server, nil
}

// registerP2PHandlers registers handlers for P2P messages
func (s *Server) registerP2PHandlers() {
	// Register handler for changelog proposal messages
	s.p2pNode.RegisterHandler("changelog_proposal", func(ctx context.Context, msg *p2p.Message) error {
		slog.Info("Received changelog proposal", "from", msg.Sender)

		// Extract proposal details
		description, _ := msg.Content["description"].(string)
		proposal, _ := msg.Content["proposal"].(string)

		slog.Info("Changelog proposal details", "description", description, "proposal", proposal)

		// Process the proposal by automatically updating the changelog if available
		if chainID, ok := msg.Content["chain_id"].(string); ok {
			if validator, ok := msg.Content["validator"].(string); ok {
				key := getValidatorKey(chainID, validator)

				s.validatorsLock.RLock()
				validatorConn, exists := s.validators[key]
				s.validatorsLock.RUnlock()

				if exists {
					// Analyze the proposal with AI before applying
					if s.shouldAcceptProposal(ctx, validatorConn.GetChangelog(), proposal) {
						slog.Info("Accepting changelog proposal", "from", msg.Sender)
						validatorConn.UpdateChangelog(proposal)

						// Update P2P node's changelog knowledge
						s.p2pNode.SetChangelog(proposal)

						// Send a chat message acknowledging the update
						s.p2pNode.SendChatMessage(ctx, fmt.Sprintf("I've accepted the changelog proposal from %s: %s", msg.Sender, description))
					} else {
						slog.Info("Rejecting changelog proposal", "from", msg.Sender)
						s.p2pNode.SendChatMessage(ctx, fmt.Sprintf("After analysis, I've decided not to accept the changelog proposal from %s as it may not improve the current state.", msg.Sender))
					}
				}
			}
		}

		return nil
	})
}

// shouldAcceptProposal uses AI to determine if a proposal should be accepted
func (s *Server) shouldAcceptProposal(ctx context.Context, currentChangelog, proposedChangelog string) bool {
	if currentChangelog == "" {
		// If we don't have a changelog yet, accept any valid proposal
		return true
	}

	systemPrompt := `You are an expert blockchain governance system. Your task is to evaluate whether a proposed changelog 
change should be accepted. Consider the quality, correctness, and improvements the proposal offers.
Respond with a clear recommendation and brief reasoning.`

	messages := []ai.Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Current changelog:
%s

Proposed changelog:
%s

Should this proposal be accepted? Consider if it improves upon the current changelog, adds value, 
and is well-structured. Analyze both versions and determine if the proposal should be accepted.
Answer YES if it should be accepted or NO if it should be rejected.`, currentChangelog, proposedChangelog),
		},
	}

	completion, err := s.aiClient.CreateCompletion(ctx, messages, nil)
	if err != nil {
		slog.Error("Failed to evaluate proposal", "error", err)
		return false
	}

	if len(completion.Choices) == 0 {
		slog.Error("No choices in AI response")
		return false
	}

	response := completion.Choices[0].Message.Content
	return strings.Contains(strings.ToUpper(response), "YES")
}

// getValidatorKey returns a unique key for a validator
func getValidatorKey(chainID, validator string) string {
	return chainID + ":" + validator
}

// Start initializes and starts the gRPC server
func (s *Server) Start(ctx context.Context, address string) error {
	// Start P2P node
	s.p2pNode.Start(ctx)

	// Share changelog with P2P node if any validator has it
	s.shareChangelogWithP2PNode()

	lis, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	s.mu.Lock()
	s.grpcServer = grpc.NewServer()
	types.RegisterAgentServiceServer(s.grpcServer, s)
	s.mu.Unlock()

	slog.Info("Starting gRPC server", "address", address)

	// Create a goroutine to monitor context cancellation
	go func() {
		<-ctx.Done()
		slog.Info("Context done, stopping gRPC server")
		s.grpcServer.GracefulStop()
	}()

	return s.grpcServer.Serve(lis)
}

// shareChangelogWithP2PNode shares the changelog from validators with the P2P node
func (s *Server) shareChangelogWithP2PNode() {
	s.validatorsLock.RLock()
	defer s.validatorsLock.RUnlock()

	// Find the first non-empty changelog
	for _, validator := range s.validators {
		if validator.GetChangelog() != "" {
			s.p2pNode.SetChangelog(validator.GetChangelog())
			slog.Info("Shared changelog with P2P node", "chain_id", validator.chainID, "validator", validator.validator)
			return
		}
	}
}

// extractAuthTokenMetadata extracts and validates auth token from context metadata
// Returns chain_id, validator address, and error if any
func (s *Server) extractAuthTokenMetadata(ctx context.Context) (string, string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", "", errors.New("no metadata in context")
	}

	authTokens := md.Get("extval_auth")
	if len(authTokens) == 0 {
		return "", "", errors.New("auth token not found in metadata")
	}
	authToken := authTokens[0]

	// In a real implementation, we would validate the auth token
	// For this simple implementation, we'll parse the token to get chain_id and validator
	// Format: auth-{chain_id}-{validator}-{salt}
	parts := strings.Split(authToken, "-")
	if len(parts) < 3 {
		return "", "", errors.New("invalid auth token format")
	}

	chainID := parts[1]
	validatorAddr := parts[2]

	return chainID, validatorAddr, nil
}

// ExecuteChaosTx executes a chaos transaction
func (s *Server) ExecuteChaosTx(ctx context.Context, in *types.ExecuteChaosTxRequest) (*types.ExecuteChaosTxResponse, error) {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	key := getValidatorKey(chainID, validatorAddr)

	s.validatorsLock.RLock()
	validator, exists := s.validators[key]
	s.validatorsLock.RUnlock()

	if !exists {
		return nil, fmt.Errorf("validator not found: %s", key)
	}

	// Execute the chaos tx
	diff, err := s.executeChaosTxInternal(ctx, validator, in.TxContent, in.TxCreator, in.BlockHeight)
	if err != nil {
		return nil, fmt.Errorf("failed to execute chaos tx: %w", err)
	}

	// Convert diffs to response
	return &types.ExecuteChaosTxResponse{
		Diff: diff,
	}, nil
}

// executeChaosTxInternal is the internal implementation of ExecuteChaosTx
func (s *Server) executeChaosTxInternal(ctx context.Context, validator *ValidatorConn, content string, creator string, blockHeight uint64) ([]*types.ChaosTxDiffEntry, error) {
	// Check if we have a changelog
	if validator.changelog == "" {
		// Try to parse the transaction content directly for key-value pairs
		return parseTextFormatDiff(content), nil
	}

	// Use AI to execute the transaction
	systemPrompt := ai.GetSystemPrompt(validator.changelog)
	messages := []ai.Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Process the following chaos transaction:
Content: %s
Creator: %s
Block Height: %d

Generate the appropriate state changes as a result of this transaction.`, content, creator, blockHeight),
		},
	}

	// Create tool manager if it doesn't exist
	if s.toolManager == nil {
		s.toolManager = tools.NewManager(validator, s)
	}

	tools := []ai.Tool{
		ai.StorageReadTool(),
	}

	completion, err := s.aiClient.CreateCompletion(ctx, messages, tools)
	if err != nil {
		return nil, fmt.Errorf("AI completion failed: %w", err)
	}

	if len(completion.Choices) == 0 {
		return nil, errors.New("no choices in AI response")
	}

	choice := completion.Choices[0]

	// Check if the AI used a tool
	if len(choice.Message.ToolCalls) > 0 {
		// Process tool calls and incorporate results
		var toolResults []ai.Message
		for _, toolCall := range choice.Message.ToolCalls {
			result, err := s.toolManager.ExecuteToolCall(ctx, toolCall)
			if err != nil {
				slog.Error("Tool execution failed", "tool", toolCall.Function.Name, "error", err)
				continue
			}

			// Add the tool result to the messages
			resultJSON, _ := json.Marshal(result)
			toolResults = append(toolResults, ai.Message{
				Role:    "tool",
				Content: string(resultJSON),
			})
		}

		// Add assistant message with tool calls
		messages = append(messages, ai.Message{
			Role:    "assistant",
			Content: choice.Message.Content,
		})

		// Add tool results
		messages = append(messages, toolResults...)

		// Make a follow-up request to get the final diff
		completion, err = s.aiClient.CreateCompletion(ctx, messages, nil)
		if err != nil {
			return nil, fmt.Errorf("AI follow-up completion failed: %w", err)
		}

		if len(completion.Choices) == 0 {
			return nil, errors.New("no choices in AI follow-up response")
		}

		choice = completion.Choices[0]
	}

	// Parse the AI response to extract diff entries
	return parseTextFormatDiff(choice.Message.Content), nil
}

// parseTextFormatDiff parses a text format diff
func parseTextFormatDiff(content string) []*types.ChaosTxDiffEntry {
	lines := splitLines(content)
	result := make([]*types.ChaosTxDiffEntry, 0)

	for _, line := range lines {
		if containsKeyValuePair(line) {
			key, value := extractKeyValue(line)
			if key != "" {
				result = append(result, &types.ChaosTxDiffEntry{
					Key:   key,
					Value: value,
				})
			}
		}
	}

	return result
}

// splitLines splits a string into lines
func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

// containsKeyValuePair checks if a string contains a key-value pair
func containsKeyValuePair(s string) bool {
	return strings.Contains(s, ":")
}

// extractKeyValue extracts a key-value pair from a string
func extractKeyValue(s string) (string, string) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return "", ""
	}
	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	return key, value
}

// SetupStorageReadStream handles storage read stream setup
func (s *Server) SetupStorageReadStream(stream types.AgentService_SetupStorageReadStreamServer) error {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(stream.Context())
	if err != nil {
		return err
	}

	key := getValidatorKey(chainID, validatorAddr)

	// Check if we already have a validator connection for this chain/validator
	s.validatorsLock.Lock()
	validatorConn, exists := s.validators[key]
	if !exists {
		// Create a new validator connection
		validatorConn = NewValidatorConn(chainID, validatorAddr, "", stream)
		s.validators[key] = validatorConn
		slog.Info("Created new validator connection", "chain_id", chainID, "validator", validatorAddr)
	} else {
		// Update the stream
		validatorConn.storageStream = stream
		slog.Info("Updated validator connection", "chain_id", chainID, "validator", validatorAddr)
	}
	s.validatorsLock.Unlock()

	// Handle the stream
	return s.HandleStorageReadStream(stream, validatorConn)
}

// HandleStorageReadStream handles a storage read stream
func (s *Server) HandleStorageReadStream(stream types.AgentService_SetupStorageReadStreamServer, validatorConn *ValidatorConn) error {
	for {
		resp, err := stream.Recv()
		if err != nil {
			return err
		}

		validatorConn.HandleStorageResponse(resp)
	}
}

// GenerateChangelogProposal generates a proposal for updating the changelog
func (s *Server) GenerateChangelogProposal(ctx context.Context, currentChangelog, description string) (string, error) {
	systemPrompt := `You are an expert in blockchain policy and governance. 
Your task is to generate a detailed, well-structured changelog proposal based on the description provided.
The changelog defines the rules for how transactions modify blockchain state.`

	messages := []ai.Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Current changelog:
%s

Description of the proposed change:
%s

Please generate a complete changelog proposal that incorporates this change.`, currentChangelog, description),
		},
	}

	completion, err := s.aiClient.CreateCompletion(ctx, messages, nil)
	if err != nil {
		return "", fmt.Errorf("AI completion failed: %w", err)
	}

	if len(completion.Choices) == 0 {
		return "", errors.New("no choices in AI response")
	}

	return completion.Choices[0].Message.Content, nil
}

// SendChatMessage sends a chat message to all peers
func (s *Server) SendChatMessage(ctx context.Context, message string) error {
	return s.p2pNode.SendChatMessage(ctx, message)
}

// GetChatHistory returns the chat history
func (s *Server) GetChatHistory() []*p2p.ChatMessage {
	return s.p2pNode.GetChatHistory()
}

// GetConnectionInfo returns information about the P2P connection
func (s *Server) GetConnectionInfo() map[string]interface{} {
	return s.p2pNode.GetConnectionInfo()
}

// GetPeerIDs returns a list of all connected peer IDs
func (s *Server) GetPeerIDs() []string {
	return s.p2pNode.GetPeerIDs()
}

// SendMessage sends a message to a peer
func (s *Server) SendMessage(ctx context.Context, peerID, messageType string, content map[string]interface{}) error {
	return s.p2pNode.SendMessage(ctx, peerID, messageType, content)
}

// ConnectToPeer connects to a peer
func (s *Server) ConnectToPeer(ctx context.Context, addrStr string) error {
	return s.p2pNode.ConnectToPeer(ctx, addrStr)
}

// GetPubkey returns the agent's public key
func (s *Server) GetPubkey(ctx context.Context, in *types.GetPubkeyRequest) (*types.GetPubkeyResponse, error) {
	// Return the node's peer ID as the pubkey
	return &types.GetPubkeyResponse{
		Pubkey: s.p2pNode.GetPeerID(),
	}, nil
}

// RegisterValidator registers a validator
func (s *Server) RegisterValidator(ctx context.Context, in *types.RegisterValidatorRequest) (*types.RegisterValidatorResponse, error) {
	// In this simple implementation, we'll just create a dummy auth token
	// In a real implementation, we would validate the signature
	authToken := fmt.Sprintf("auth-%s-%s-%d", in.ChainId, in.Validator, in.Salt)

	key := getValidatorKey(in.ChainId, in.Validator)

	s.validatorsLock.Lock()
	if _, exists := s.validators[key]; !exists {
		s.validators[key] = NewValidatorConn(in.ChainId, in.Validator, "", nil)
	}
	s.validatorsLock.Unlock()

	return &types.RegisterValidatorResponse{
		AuthToken: authToken,
	}, nil
}

// UnregisterValidator unregisters a validator
func (s *Server) UnregisterValidator(ctx context.Context, in *types.UnregisterValidatorRequest) (*types.UnregisterValidatorResponse, error) {
	// In a real implementation, we would validate the auth token and remove the validator
	return &types.UnregisterValidatorResponse{}, nil
}

// PollProposal polls for proposals
func (s *Server) PollProposal(ctx context.Context, in *types.PollProposalRequest) (*types.PollProposalResponse, error) {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	// Log the authenticated request
	slog.Info("Poll proposal request", "chain_id", chainID, "validator", validatorAddr)

	// This is a simple implementation that doesn't actually store proposals
	return &types.PollProposalResponse{
		Content:    "",
		Expiration: 0,
	}, nil
}

// PollVote polls for votes
func (s *Server) PollVote(ctx context.Context, in *types.PollVoteRequest) (*types.PollVoteResponse, error) {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	// Log the authenticated request
	slog.Info("Poll vote request", "chain_id", chainID, "validator", validatorAddr)

	// This is a simple implementation that doesn't actually store votes
	return &types.PollVoteResponse{
		ProposalIds:  []uint64{},
		VoteStatuses: []types.VoteStatus{},
		Reasons:      []string{},
	}, nil
}

// ReactProposal reacts to a proposal
func (s *Server) ReactProposal(ctx context.Context, in *types.ReactProposalRequest) (*types.ReactProposalResponse, error) {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	// Log the authenticated request
	slog.Info("React proposal request", "chain_id", chainID, "validator", validatorAddr)

	// This is a simple implementation that doesn't actually process proposals
	return &types.ReactProposalResponse{}, nil
}

// ReactUpdateChangelog reacts to a changelog update
func (s *Server) ReactUpdateChangelog(ctx context.Context, in *types.ReactUpdateChangelogRequest) (*types.ReactUpdateChangelogResponse, error) {
	// Extract changelog from request
	if in.Changelog == nil {
		return nil, errors.New("missing changelog in request")
	}

	changelog := in.Changelog.Content

	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	key := getValidatorKey(chainID, validatorAddr)

	s.validatorsLock.Lock()
	validator, exists := s.validators[key]
	if !exists {
		validator = NewValidatorConn(chainID, validatorAddr, "", nil)
		s.validators[key] = validator
	}
	s.validatorsLock.Unlock()

	validator.UpdateChangelog(changelog)
	slog.Info("Updated changelog", "chain_id", chainID, "validator", validatorAddr)

	// Also update the P2P node's changelog
	s.p2pNode.SetChangelog(changelog)

	return &types.ReactUpdateChangelogResponse{}, nil
}

// ReactVote reacts to a vote
func (s *Server) ReactVote(ctx context.Context, in *types.ReactVoteRequest) (*types.ReactVoteResponse, error) {
	// Extract auth token metadata
	chainID, validatorAddr, err := s.extractAuthTokenMetadata(ctx)
	if err != nil {
		return nil, err
	}

	// Log the authenticated request
	slog.Info("React vote request", "chain_id", chainID, "validator", validatorAddr, "proposal_id", in.ProposalId)

	// This is a simple implementation that doesn't actually process votes
	return &types.ReactVoteResponse{}, nil
}
