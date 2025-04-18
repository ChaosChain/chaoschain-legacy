package config

// Config holds all configuration options for the agent
type Config struct {
	// Address is the gRPC server address in the format of host:port
	Address string

	// LogLevel is the logging level (debug, info, warn, error)
	LogLevel string

	// AIModel is the AI model to use for processing
	AIModel string

	// MockAI enables the mock AI client instead of using a real API
	MockAI bool

	// P2PListenAddrs are the multiaddresses to listen on for P2P connections
	P2PListenAddrs []string

	// ConnectAddrs are the multiaddresses to connect to
	ConnectAddrs []string
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Address:        ":50051",
		LogLevel:       "info",
		AIModel:        "gpt-4o-mini",
		MockAI:         false,
		P2PListenAddrs: []string{"/ip4/0.0.0.0/tcp/0"},
		ConnectAddrs:   []string{},
	}
}
