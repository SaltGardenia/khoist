package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/devantler-tech/khoist/internal/config"
	"github.com/devantler-tech/khoist/internal/contractprobe"
	"github.com/devantler-tech/khoist/pkg/featureflag"
)

// main exposes only private management endpoints and reports process failures without contract contents.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		slog.Error("run contract probe", "error", err)
		os.Exit(1)
	}
}

const usage = `usage: contract-probe

Checks that a published contract URL is reachable and serves readiness
on port 8081. It takes no arguments. Configure it with environment
variables:

	CONTRACT_PROBE_URL          HTTPS URL of the contract to probe
	CONTRACT_READINESS_ENABLED  true enables contract readiness checks
`

// run configures the default-off release flag and cancels active probes during shutdown.
func run(args []string, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-help" || args[0] == "-h") {
		if _, err := io.WriteString(out, usage); err != nil {
			return errors.New("write contract-probe help")
		}
		return nil
	}
	if len(args) > 0 {
		return errors.New("contract-probe takes no arguments")
	}
	enabled, err := config.ContractReadinessEnabled(os.Getenv("CONTRACT_READINESS_ENABLED"))
	if err != nil {
		return errors.New("CONTRACT_READINESS_ENABLED must be a boolean")
	}
	flags, err := featureflag.NewClient(
		"contract-probe",
		featureflag.NewProvider(map[string]bool{"contract-readiness": enabled}),
	)
	if err != nil {
		return errors.New("initialize contract release flag")
	}
	service := contractprobe.NewService(
		os.Getenv("CONTRACT_PROBE_URL"),
		func(ctx context.Context) bool { return featureflag.Enabled(ctx, flags, "contract-readiness") },
	)
	defer service.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Addr:              ":8081",
		Handler:           service,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8 << 10,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err = <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	err = server.Shutdown(shutdown)
	_ = server.Close()
	return err
}
