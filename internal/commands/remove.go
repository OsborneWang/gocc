package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"gocc/internal/config"
)

// Remove handles the remove server command
func Remove(name string) error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Check if server exists
	server, err := cfg.GetServer(name)
	if err != nil {
		return fmt.Errorf("server '%s' not found", name)
	}

	// Display server info and ask for confirmation
	fmt.Printf("Server to remove:\n")
	fmt.Printf("  Name: %s\n", server.Name)
	fmt.Printf("  Host: %s:%s\n", server.Host, server.Port)
	fmt.Printf("  User: %s\n", server.User)
	fmt.Print("\nAre you sure you want to remove this server? (yes/no): ")

	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read confirmation: %w", err)
	}

	response = strings.ToLower(strings.TrimSpace(response))
	if response != "yes" && response != "y" {
		fmt.Println("Operation cancelled.")
		return nil
	}

	// Remove server from configuration
	if err := cfg.RemoveServer(name); err != nil {
		return fmt.Errorf("failed to remove server: %w", err)
	}

	// Save configuration
	if err := config.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\n✓ Server '%s' removed successfully!\n", name)
	return nil
}
