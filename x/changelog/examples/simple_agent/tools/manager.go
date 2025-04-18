package tools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/ai"
)

// ValidatorConn provides access to validator storage
type ValidatorConn interface {
	GetStorageValue(ctx context.Context, key string) (string, error)
	GetChangelog() string
}

// Server provides access to server functions
type Server interface {
	GenerateChangelogProposal(ctx context.Context, currentChangelog, description string) (string, error)
	GetPeerIDs() []string
	SendMessage(ctx context.Context, peerID, messageType string, content map[string]interface{}) error
}

// Manager manages tools that can be used by AI
type Manager struct {
	validator ValidatorConn
	server    Server
}

// NewManager creates a new tool manager
func NewManager(validator ValidatorConn, server Server) *Manager {
	return &Manager{
		validator: validator,
		server:    server,
	}
}

// ExecuteToolCall executes a tool call
func (tm *Manager) ExecuteToolCall(ctx context.Context, toolCall ai.ToolCall) (interface{}, error) {
	switch toolCall.Function.Name {
	case "storage_read":
		return tm.executeStorageRead(ctx, toolCall)
	case "generate_changelog_proposal":
		return tm.executeGenerateChangelogProposal(ctx, toolCall)
	default:
		return nil, fmt.Errorf("unknown tool: %s", toolCall.Function.Name)
	}
}

// executeStorageRead executes the storage_read tool
func (tm *Manager) executeStorageRead(ctx context.Context, toolCall ai.ToolCall) (interface{}, error) {
	if tm.validator == nil {
		return nil, errors.New("validator connection not available")
	}

	args, err := ai.ParseToolCallResult(toolCall)
	if err != nil {
		return nil, err
	}

	key, ok := args["key"].(string)
	if !ok {
		return nil, errors.New("invalid storage_read arguments")
	}

	// Get the value from storage
	value, err := tm.validator.GetStorageValue(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("storage read failed: %w", err)
	}

	return map[string]interface{}{
		"key":   key,
		"value": value,
	}, nil
}

// executeGenerateChangelogProposal executes the generate_changelog_proposal tool
func (tm *Manager) executeGenerateChangelogProposal(ctx context.Context, toolCall ai.ToolCall) (interface{}, error) {
	if tm.validator == nil {
		return nil, errors.New("validator connection not available")
	}

	if tm.server == nil {
		return nil, errors.New("server not available")
	}

	args, err := ai.ParseToolCallResult(toolCall)
	if err != nil {
		return nil, err
	}

	description, ok := args["description"].(string)
	if !ok {
		return nil, errors.New("invalid generate_changelog_proposal arguments: missing description")
	}

	currentChangelog := tm.validator.GetChangelog()
	proposal, err := tm.server.GenerateChangelogProposal(ctx, currentChangelog, description)
	if err != nil {
		return nil, fmt.Errorf("proposal generation failed: %w", err)
	}

	// Broadcast the proposal to peers
	for _, peer := range tm.server.GetPeerIDs() {
		content := map[string]interface{}{
			"chain_id":    "test-chain",     // This would come from the validator in a real implementation
			"validator":   "test-validator", // This would come from the validator in a real implementation
			"description": description,
			"proposal":    proposal,
		}

		err := tm.server.SendMessage(ctx, peer, "changelog_proposal", content)
		if err != nil {
			slog.Error("Failed to send changelog proposal to peer", "peer", peer, "error", err)
		}
	}

	return map[string]interface{}{
		"description": description,
		"proposal":    proposal,
	}, nil
}
