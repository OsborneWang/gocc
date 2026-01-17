package commands

import (
	"fmt"

	"gocc/internal/config"
	"gocc/internal/ssh"
)

// Connect handles the connect to server command
func Connect(name string) error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Get server configuration
	server, err := cfg.GetServer(name)
	if err != nil {
		return fmt.Errorf("server '%s' not found. Use 'gocc list' to see available servers", name)
	}

	// Display connection info
	fmt.Printf("Connecting to %s (%s@%s:%s)...\n", server.Name, server.User, server.Host, server.Port)

	// Establish SSH connection
	if err := ssh.Connect(server); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	fmt.Println("\nConnection closed.")
	return nil
}
