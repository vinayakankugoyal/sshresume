package main

import (
	"context"
	"errors"
	"flag"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/vinayakankugoyal/sshresume/pkg/config"
	"github.com/vinayakankugoyal/sshresume/pkg/pqcrypto"
	"github.com/vinayakankugoyal/sshresume/pkg/teahandler"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

var (
	host    = flag.String("host", "localhost", "address to bind to")
	port    = flag.String("port", "23234", "port to bind to")
	fileDir = flag.String("dir", "./resume", "path to config file")
)

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)
	flag.Parse()

	cfg, err := config.Load(*fileDir)
	if err != nil {
		log.Fatal("Failed to load config", "error", err)
	}

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(*host, *port)),
		// Two host keys: ML-DSA-65 (post-quantum) for clients that support it,
		// Ed25519 for stock OpenSSH, which can't verify ML-DSA yet.
		pqcrypto.WithMLDSAHostKey(".ssh/id_mldsa65"),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		pqcrypto.WithPostQuantumOnly(),
		wish.WithMiddleware(
			bubbletea.Middleware(teahandler.NewHandler(cfg)),
			activeterm.Middleware(), // Bubble Tea apps usually require a PTY.
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatal("Could not start server", "error", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Info("Starting SSH server", "host", *host, "port", *port)
	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("Could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer func() { cancel() }()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("Could not stop server", "error", err)
	}
}
