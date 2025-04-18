package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// AIClient defines an interface for AI completion clients
type AIClient interface {
	CreateCompletion(ctx context.Context, messages []Message, tools []Tool) (*CompletionResponse, error)
}

// Client represents a client for interacting with OpenAI APIs
type Client struct {
	apiKey     string
	apiBaseURL string
	modelID    string
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Tool defines the interface for tools available to the AI
type Tool struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}

// FunctionDefinition defines a function that can be called by the AI
type FunctionDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// ToolCall represents a tool call made by the AI
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// CompletionRequest is a request to the OpenAI API
type CompletionRequest struct {
	Model      string    `json:"model"`
	Messages   []Message `json:"messages"`
	Tools      []Tool    `json:"tools,omitempty"`
	ToolChoice string    `json:"tool_choice,omitempty"`
}

// CompletionResponse is a response from the OpenAI API
type CompletionResponse struct {
	ID                string `json:"id"`
	Object            string `json:"object"`
	Created           int64  `json:"created"`
	Model             string `json:"model"`
	SystemFingerprint string `json:"system_fingerprint"`
	Choices           []struct {
		Index   int `json:"index"`
		Message struct {
			Role      string     `json:"role"`
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls,omitempty"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// NewClient creates a new AI client
func NewClient(modelID string) (*Client, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable not set")
	}

	apiBaseURL := os.Getenv("OPENAI_API_BASE_URL")
	if apiBaseURL == "" {
		apiBaseURL = "https://api.openai.com/v1/chat/completions"
	}

	return &Client{
		apiKey:     apiKey,
		apiBaseURL: apiBaseURL,
		modelID:    modelID,
	}, nil
}

// CreateCompletion sends a completion request to the AI API
func (c *Client) CreateCompletion(ctx context.Context, messages []Message, tools []Tool) (*CompletionResponse, error) {
	toolChoice := "auto"
	if len(tools) > 0 {
		toolChoice = "any"
	}

	requestBody := CompletionRequest{
		Model:      c.modelID,
		Messages:   messages,
		Tools:      tools,
		ToolChoice: toolChoice,
	}

	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.apiBaseURL, bytes.NewBuffer(requestJSON))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var completionResponse CompletionResponse
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&completionResponse)
	if err != nil {
		return nil, err
	}

	return &completionResponse, nil
}

// GetSystemPrompt generates the system prompt for the AI with changelog context
func GetSystemPrompt(changelog string) string {
	return strings.TrimSpace(`
You are an advanced blockchain agent responsible for processing chaos transactions.
You have access to specialized tools for reading and modifying blockchain state.

CHANGELOG:
` + changelog + `

Your primary goal is to analyze transaction content, determine the appropriate actions,
and generate state changes that follow the constraints defined in the changelog.
Always respect the rules defined in the changelog when making state modifications.
`)
}

// StorageReadTool returns a tool definition for reading storage
func StorageReadTool() Tool {
	return Tool{
		Type: "function",
		Function: FunctionDefinition{
			Name:        "storage_read",
			Description: "Read a value from blockchain storage by key",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"key": map[string]interface{}{
						"type":        "string",
						"description": "The key to read from storage",
					},
				},
				"required": []string{"key"},
			},
		},
	}
}

// GenerateChangelogProposalTool returns a tool definition for generating changelog proposals
func GenerateChangelogProposalTool() Tool {
	return Tool{
		Type: "function",
		Function: FunctionDefinition{
			Name:        "generate_changelog_proposal",
			Description: "Generate a proposal for updating the changelog",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"description": map[string]interface{}{
						"type":        "string",
						"description": "Description of the proposed change",
					},
					"proposal": map[string]interface{}{
						"type":        "string",
						"description": "The actual proposal text (leave empty to generate a proposal)",
					},
				},
				"required": []string{"description"},
			},
		},
	}
}

// ParseToolCallResult parses the result of a tool call
func ParseToolCallResult(toolCall ToolCall) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(toolCall.Function.Arguments), &result)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tool call arguments: %w", err)
	}
	return result, nil
}
