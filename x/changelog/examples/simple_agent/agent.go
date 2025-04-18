package agent

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chaoschain/chaos-exec/x/changelog/examples/simple_agent/server"
)

// ConnectToPeers connects to the specified peers
func ConnectToPeers(ctx context.Context, server *server.Server, addresses []string) {
	for _, addrStr := range addresses {
		go func(addrStr string) {
			slog.Info("Attempting to connect to peer", "addr", addrStr)

			// Connection will be handled internally by the server using libp2p
			err := server.ConnectToPeer(ctx, addrStr)
			if err != nil {
				slog.Error("Failed to connect to peer", "addr", addrStr, "error", err)
			}
		}(addrStr)
	}
}

// RunServer runs the agent server
func RunServer(address string, p2pListenAddrs []string, connectAddrs []string, srv *server.Server) error {
	// Create a context that will be canceled on signal
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		slog.Info("Received signal, shutting down", "signal", sig)
		cancel()
	}()

	// Print connection info
	connectionInfo := srv.GetConnectionInfo()
	slog.Info("P2P connection info", "info", fmt.Sprintf("%+v", connectionInfo))

	// Print instructions
	if connectionInfo["status"] == "connected" {
		multiaddrs := make([]string, 0)
		for _, addr := range connectionInfo["addresses"].([]string) {
			peerID := connectionInfo["peer_id"].(string)
			multiaddr := fmt.Sprintf("%s/p2p/%s", addr, peerID)
			multiaddrs = append(multiaddrs, multiaddr)
		}

		fmt.Println("\n=== P2P Connection Information ===")
		fmt.Println("Node ID:", connectionInfo["node_id"])
		fmt.Println("Peer ID:", connectionInfo["peer_id"])
		fmt.Println("\nTo connect to this node, use one of these multiaddresses:")
		for _, addr := range multiaddrs {
			fmt.Println("  ", addr)
		}
		fmt.Println("\nYou can use these addresses with the --connect flag when starting another agent.")
		fmt.Println("=== Autonomous Agent is Running ===")
		fmt.Println("This agent will automatically interact with peers and generate proposals.")
		fmt.Println("Press Ctrl+C to stop the agent.")
		fmt.Println("=============================\n")
	}

	// Connect to peers if addresses were provided
	if len(connectAddrs) > 0 {
		fmt.Printf("Connecting to %d peer(s)...\n", len(connectAddrs))
		// Give the P2P node a moment to initialize
		time.Sleep(1 * time.Second)
		ConnectToPeers(ctx, srv, connectAddrs)
	}

	// Start the server
	slog.Info("Starting agent server", "address", address)
	err := srv.Start(ctx, address)
	if err != nil {
		return err
	}

	// Wait for context cancellation
	<-ctx.Done()
	return nil
}
