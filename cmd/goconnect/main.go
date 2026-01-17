package main

import (
	"fmt"
	"os"

	"gocc/internal/commands"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: server name is required")
			fmt.Println("Usage: gocc add <server-name>")
			os.Exit(1)
		}
		if err := commands.Add(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "list", "ls":
		if err := commands.List(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "connect":
		if len(os.Args) < 3 {
			fmt.Println("Error: server name is required")
			fmt.Println("Usage: gocc connect <server-name>")
			os.Exit(1)
		}
		if err := commands.Connect(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "remove", "rm":
		if len(os.Args) < 3 {
			fmt.Println("Error: server name is required")
			fmt.Println("Usage: gocc remove <server-name>")
			os.Exit(1)
		}
		if err := commands.Remove(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "help", "-h", "--help":
		printUsage()

	default:
		// Try to connect directly using the argument as server name
		if err := commands.Connect(command); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Println("\nUse 'gocc help' to see available commands")
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Println(`goConnect - SSH Connection Manager

USAGE:
    gocc <command> [arguments]

COMMANDS:
    add <name>        Add a new server configuration
    list              List all configured servers (alias: ls)
    connect <name>    Connect to a server (alias: <name>)
    remove <name>     Remove a server configuration (alias: rm)
    help              Show this help message

EXAMPLES:
    gocc add prod-server
    gocc list
    gocc connect prod-server
    gocc prod-server          # shorthand for connect
    gocc remove prod-server

CONFIGURATION:
    Config file location: ~/.config/goConnect/config.json (Linux/macOS)
                         %APPDATA%\goConnect\config.json (Windows)

NOTES:
    - Passwords are stored in plain text with file permissions 0600
    - This is a learning project - use at your own risk
    - For production use, consider SSH key authentication instead`)
}
