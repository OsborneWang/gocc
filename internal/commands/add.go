package commands

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gocc/internal/config"
)

// Add handles the add server command
func Add(name string) error {
	// Load existing configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Check if server already exists
	if _, err := cfg.GetServer(name); err == nil {
		return fmt.Errorf("server '%s' already exists", name)
	}

	reader := bufio.NewReader(os.Stdin)

	// Prompt for server details
	fmt.Printf("Adding new server: %s\n", name)
	fmt.Println("Please enter the following details:")

	// Get host
	fmt.Print("Host (IP or domain): ")
	host, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read host: %w", err)
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	// Get port
	fmt.Print("Port [22]: ")
	portStr, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read port: %w", err)
	}
	portStr = strings.TrimSpace(portStr)
	if portStr == "" {
		portStr = "22"
	}

	// Validate port
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port number: must be between 1 and 65535")
	}

	// Get username
	fmt.Print("Username: ")
	user, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read username: %w", err)
	}
	user = strings.TrimSpace(user)
	if user == "" {
		return fmt.Errorf("username cannot be empty")
	}

	// Get password
	fmt.Print("Password: ")
	password, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	password = strings.TrimSpace(password)
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	// Create server configuration
	server := config.Server{
		Name:     name,
		Host:     host,
		Port:     portStr,
		User:     user,
		Password: password,
	}

	// Add server to configuration
	if err := cfg.AddServer(server); err != nil {
		return fmt.Errorf("failed to add server: %w", err)
	}

	// Save configuration
	if err := config.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\n✓ Server '%s' added successfully!\n", name)
	return nil
}
