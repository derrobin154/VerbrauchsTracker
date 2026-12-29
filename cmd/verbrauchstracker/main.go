// Command verbrauchstracker runs the server and a few maintenance tasks.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the container image has no time zone database

	"github.com/derrobin154/VerbrauchsTracker/internal/auth"
	"github.com/derrobin154/VerbrauchsTracker/internal/config"
	"github.com/derrobin154/VerbrauchsTracker/internal/db"
	"github.com/derrobin154/VerbrauchsTracker/internal/server"
	"github.com/derrobin154/VerbrauchsTracker/web"
)

// version is set by the release build.
var version = "dev"

const usage = `Usage: verbrauchstracker [command]

Commands:
  serve                      run the server (default)
  reset-password <username>  read a new password from standard input
  healthcheck                exit with status 0 if the server is healthy
  version                    print the version
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch command {
	case "serve":
		return serve(ctx, cfg)
	case "healthcheck":
		return healthcheck(ctx, cfg)
	case "reset-password":
		if len(args) != 2 {
			return errors.New("reset-password needs exactly one username")
		}
		return resetPassword(ctx, cfg, args[1])
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}

func serve(ctx context.Context, cfg config.Config) error {
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	app, err := server.New(cfg, version, pool, web.Files())
	if err != nil {
		return err
	}
	go app.Cleanup(ctx)
	go app.RunMQTT(ctx)

	srv := &http.Server{
		Addr: cfg.ListenAddr, Handler: app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // photos over a slow connection
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("server started", "address", cfg.ListenAddr, "version", version)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	timeout, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return srv.Shutdown(timeout)
}

func healthcheck(ctx context.Context, cfg config.Config) error {
	_, port, err := net.SplitHostPort(cfg.ListenAddr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/api/v1/health", nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("server answered %s", res.Status)
	}
	return nil
}

func resetPassword(ctx context.Context, cfg config.Config, username string) error {
	fmt.Fprint(os.Stderr, "New password: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	password := strings.TrimRight(line, "\r\n")
	if err != nil && password == "" {
		return errors.New("no password given")
	}
	if n := len([]rune(password)); n < 10 || len(password) > 200 {
		return errors.New("the password must have between 10 and 200 characters")
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	tag, err := pool.Exec(ctx, `WITH u AS (
			UPDATE users SET password_hash = $2, active = true WHERE lower(username) = lower($1) RETURNING id
		), s AS (DELETE FROM sessions WHERE user_id IN (SELECT id FROM u))
		SELECT id FROM u`, username, auth.HashPassword(password))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("there is no user %q", username)
	}
	fmt.Fprintln(os.Stderr, "Password changed.")
	return nil
}
