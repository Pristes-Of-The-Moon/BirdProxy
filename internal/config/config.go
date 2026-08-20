package config

import "time"

// Config contains BirdProxy runtime configuration.
type Config struct {
	ListenAddress   string
	UpstreamAddress string
	ConnectTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxConnections  int
}

// Default returns development defaults.
func Default() Config {
	return Config{
		ListenAddress:   ":8080",
		UpstreamAddress: "127.0.0.1:9000",
		ConnectTimeout:  5 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		MaxConnections:  1024,
	}
}
