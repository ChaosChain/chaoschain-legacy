package types

import (
	context "context"
	fmt "fmt"
	"sync"

	grpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type AgentClient struct {
	grpcAgentClientLock sync.RWMutex
	grpcAgentClient     AgentServiceClient

	chainID   string
	validator string

	storageStream   AgentService_SetupStorageReadStreamClient
	storageReadFunc StorageReadFunc

	conn *grpc.ClientConn

	endpoint string
	pubkey   string

	authToken string
}

type StorageReadFunc func(ctx context.Context, key string) (string, error)

func NewAgentClient(endpoint string, chainID string, validator string, storageReadFunc StorageReadFunc) (*AgentClient, error) {
	client := &AgentClient{
		chainID:         chainID,
		validator:       validator,
		storageReadFunc: storageReadFunc,
	}

	err := client.SetNewEndpoint(context.Background(), endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to set new endpoint: %w", err)
	}

	return client, nil
}

func (c *AgentClient) SetNewEndpoint(ctx context.Context, endpoint string) error {
	c.grpcAgentClientLock.Lock()
	defer c.grpcAgentClientLock.Unlock()

	if c.grpcAgentClient != nil {
		err := c.Close(ctx)
		if err != nil {
			return fmt.Errorf("failed to close grpc agent client when setting new endpoint: %w", err)
		}
	}

	c.endpoint = endpoint

	if endpoint == "" {
		return nil
	}

	conn, err := grpc.NewClient(endpoint)
	if err != nil {
		return err
	}

	agentClient := NewAgentServiceClient(conn)
	// Get agent's public key to verify it's running
	resp, err := agentClient.GetPubkey(ctx, &GetPubkeyRequest{})
	if err != nil {
		return err
	}

	c.pubkey = resp.Pubkey

	c.grpcAgentClient = agentClient
	c.conn = conn

	return nil
}

// AddAuthMetadata adds the auth token to the context metadata
func (c *AgentClient) AddAuthMetadata(ctx context.Context) context.Context {
	if c.authToken != "" {
		return metadata.AppendToOutgoingContext(ctx, "extval_auth", c.authToken)
	}
	return ctx
}

// RegisterValidator registers a validator with the agent and stores the auth token
func (c *AgentClient) RegisterValidator(ctx context.Context, signature string, salt uint64) error {
	resp, err := c.grpcAgentClient.RegisterValidator(ctx, &RegisterValidatorRequest{
		ChainId:   c.chainID,
		Validator: c.validator,
		Signature: signature,
		Salt:      salt,
	})
	if err != nil {
		return err
	}

	c.authToken = resp.AuthToken
	return nil
}

// UnregisterValidator unregisters a validator from the agent
func (c *AgentClient) UnregisterValidator(ctx context.Context) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.UnregisterValidator(ctx, &UnregisterValidatorRequest{
		AuthToken: c.authToken,
	})
	if err != nil {
		return err
	}

	c.authToken = ""
	return nil
}

type ParsedPollProposalResponse struct {
	Content    string
	Expiration uint64
}

// PollProposal polls for proposals
func (c *AgentClient) PollProposal(ctx context.Context) (*ParsedPollProposalResponse, error) {
	ctx = c.AddAuthMetadata(ctx)
	resp, err := c.grpcAgentClient.PollProposal(ctx, &PollProposalRequest{})
	if err != nil {
		return nil, err
	}

	return &ParsedPollProposalResponse{
		Content:    resp.Content,
		Expiration: resp.Expiration,
	}, nil
}

type (
	ParsedProposalVote struct {
		ProposalID uint64
		VoteStatus VoteStatus
		Reason     string
	}

	ParsedPollVoteResponse struct {
		ProposalVotes []ParsedProposalVote
	}
)

// PollVote polls for votes
func (c *AgentClient) PollVote(ctx context.Context) (*ParsedPollVoteResponse, error) {
	ctx = c.AddAuthMetadata(ctx)
	resp, err := c.grpcAgentClient.PollVote(ctx, &PollVoteRequest{})
	if err != nil {
		return nil, err
	}

	if len(resp.ProposalIds) != len(resp.VoteStatuses) || len(resp.ProposalIds) != len(resp.Reasons) {
		return nil, fmt.Errorf("proposal ids and votes length mismatch")
	}

	proposalVotes := make([]ParsedProposalVote, len(resp.ProposalIds))
	for i, proposalID := range resp.ProposalIds {
		proposalVotes[i] = ParsedProposalVote{
			ProposalID: proposalID,
			VoteStatus: resp.VoteStatuses[i],
			Reason:     resp.Reasons[i],
		}
	}

	return &ParsedPollVoteResponse{
		ProposalVotes: proposalVotes,
	}, nil
}

// ReactProposal reacts to a proposal
func (c *AgentClient) ReactProposal(ctx context.Context, proposal *Proposal) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.ReactProposal(ctx, &ReactProposalRequest{
		Proposal: proposal,
	})
	return err
}

// ReactUpdateChangelog reacts to a changelog update
func (c *AgentClient) ReactUpdateChangelog(ctx context.Context, changelog *Changelog) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.ReactUpdateChangelog(ctx, &ReactUpdateChangelogRequest{
		Changelog: changelog,
	})
	return err
}

// ReactVote reacts to a vote
func (c *AgentClient) ReactVote(ctx context.Context, proposalID uint64, vote *Vote) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.ReactVote(ctx, &ReactVoteRequest{
		ProposalId: proposalID,
		Vote:       vote,
	})
	return err
}

// ReceiveSignedProposal receives a signed proposal
func (c *AgentClient) ReceiveSignedProposal(ctx context.Context, content string, expiration uint64, signature []byte, salt uint64) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.ReceiveSignedProposal(ctx, &ReceiveSignedProposalRequest{
		Content:    content,
		Expiration: expiration,
		Signature:  signature,
		Salt:       salt,
	})
	return err
}

// ReceiveSignedVote receives a signed vote
func (c *AgentClient) ReceiveSignedVote(ctx context.Context, proposalID uint64, voteStatus VoteStatus, reason string, signature []byte, salt uint64) error {
	ctx = c.AddAuthMetadata(ctx)
	_, err := c.grpcAgentClient.ReceiveSignedVote(ctx, &ReceiveSignedVoteRequest{
		ProposalId: proposalID,
		VoteStatus: voteStatus,
		Reason:     reason,
		Signature:  signature,
		Salt:       salt,
	})
	return err
}

// ExecuteChaosTx executes a chaos transaction
func (c *AgentClient) ExecuteChaosTx(ctx context.Context, blockHeight uint64, txContent, txCreator string) ([]*ChaosTxDiffEntry, error) {
	ctx = c.AddAuthMetadata(ctx)
	resp, err := c.grpcAgentClient.ExecuteChaosTx(ctx, &ExecuteChaosTxRequest{
		BlockHeight: blockHeight,
		TxContent:   txContent,
		TxCreator:   txCreator,
	})
	if err != nil {
		return nil, err
	}

	return resp.Diff, nil
}

// SetupStorageReadStream sets up a bidirectional storage read stream
func (c *AgentClient) SetupStorageReadStream(ctx context.Context) error {
	ctx = c.AddAuthMetadata(ctx)
	stream, err := c.grpcAgentClient.SetupStorageReadStream(ctx)
	if err != nil {
		return err
	}

	c.storageStream = stream
	return nil
}

// HandleStorageRead handles a storage read operation using the bidirectional stream
// It implements the StorageReadFunc type
func (c *AgentClient) HandleStorageRead(ctx context.Context, key string) (string, error) {
	if c.storageStream == nil {
		err := c.SetupStorageReadStream(ctx)
		if err != nil {
			return "", err
		}
	}

	// Wait for incoming request from server
	req, err := c.storageStream.Recv()
	if err != nil {
		return "", err
	}

	// Check if the request matches what we expect
	if req.Key != key {
		return "", fmt.Errorf("received request for key %s but expected %s", req.Key, key)
	}

	// Get the value using the storageReadFunc
	value, err := c.storageReadFunc(ctx, key)
	if err != nil {
		return "", err
	}

	// Send the response back to the server
	err = c.storageStream.Send(&StorageReadResponse{
		Id:    req.Id,
		Key:   key,
		Value: value,
	})
	if err != nil {
		return "", err
	}

	return value, nil
}

func (c *AgentClient) Close(ctx context.Context) error {
	if c.storageStream != nil {
		c.storageStream.CloseSend()
	}
	return c.conn.Close()
}

func (c *AgentClient) GetEndpoint() string {
	return c.endpoint
}

func (c *AgentClient) GetChainID() string {
	return c.chainID
}

func (c *AgentClient) GetValidator() string {
	return c.validator
}

func (c *AgentClient) GetAuthToken() string {
	return c.authToken
}

func (c *AgentClient) GetPubkey() string {
	return c.pubkey
}
