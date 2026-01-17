package config

// Server represents an SSH server configuration
type Server struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// Config represents the application configuration
type Config struct {
	Servers []Server `json:"servers"`
}
