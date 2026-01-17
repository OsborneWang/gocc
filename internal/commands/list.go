package commands

import (
	"fmt"
	"strings"

	"gocc/internal/config"
)

// List handles the list servers command
func List() error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Check if there are any servers
	if len(cfg.Servers) == 0 {
		fmt.Println("No servers configured.")
		fmt.Println("Use 'gocc add <name>' to add a server.")
		return nil
	}

	// Print header
	fmt.Println("\nConfigured Servers:")
	fmt.Println("==================")
	fmt.Printf("%-20s %-30s %-8s %-15s\n", "NAME", "HOST", "PORT", "USER")
	fmt.Println(strings.Repeat("-", 75))

	// Print each server
	for _, server := range cfg.Servers {
		fmt.Printf("%-20s %-30s %-8s %-15s\n",
			server.Name,
			server.Host,
			server.Port,
			server.User,
		)
	}

	fmt.Printf("\nTotal: %d server(s)\n", len(cfg.Servers))
	return nil
}
