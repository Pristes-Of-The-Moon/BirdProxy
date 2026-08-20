package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Pristes-Of-The-Moon/BirdProxy/internal/config"
	"github.com/Pristes-Of-The-Moon/BirdProxy/internal/server"
)

func main() {
	cfg := config.Default()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	handler := server.NewHandler(
		cfg.UpstreamAddress,
		cfg.ConnectTimeout,
	)

	proxyServer := server.New(
		cfg.ListenAddress,
		handler,
		cfg.MaxConnections,
	)

	fmt.Printf(
		"BirdProxy listening on %s -> %s\n",
		cfg.ListenAddress,
		cfg.UpstreamAddress,
	)

	if err := proxyServer.Run(ctx); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"BirdProxy error: %v\n",
			err,
		)

		os.Exit(1)
	}

	fmt.Println("BirdProxy stopped")
}
