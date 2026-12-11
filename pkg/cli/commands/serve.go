package commands

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/app/bootstrap"
	"github.com/spf13/cobra"
)

func ServeCmd(newApp func() *app.Application) *cobra.Command {
	var addr string
	var watch bool
	var watchCmd string
	var watchInterval time.Duration

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the application HTTP server",
		RunE: func(_ *cobra.Command, _ []string) error {
			if watch {
				return runWatchServe(watchServeOptions{
					addr:     addr,
					cmd:      watchCmd,
					interval: watchInterval,
				})
			}
			a := newApp()
			if err := a.Boot(); err != nil {
				return err
			}
			bootstrap.RegisterRoutes(a)
			fmt.Printf("LokaGo serving on %s\n", addr)
			return a.Listen(addr)
		},
	}
	cmd.Flags().StringVar(&addr, "addr", ":8080", "listen address")
	cmd.Flags().BoolVar(&watch, "watch", false, "watch for file changes and restart automatically (dev mode)")
	cmd.Flags().StringVar(&watchCmd, "watch-cmd", "go run .", "command to run when --watch is enabled")
	cmd.Flags().DurationVar(&watchInterval, "watch-interval", 800*time.Millisecond, "poll interval for --watch")
	return cmd
}

type watchServeOptions struct {
	addr     string
	cmd      string
	interval time.Duration
}

func runWatchServe(opts watchServeOptions) error {
	if opts.interval <= 0 {
		opts.interval = 800 * time.Millisecond
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf("LokaGo dev watcher started\n")
	fmt.Printf("watching: %s\n", root)
	fmt.Printf("command:  %s\n", opts.cmd)

	var (
		mu      sync.Mutex
		child   *exec.Cmd
		childMu sync.Mutex
	)

	startChild := func() {
		childMu.Lock()
		defer childMu.Unlock()
		c := buildWatchCommand(contextWithoutCancel(ctx), opts.cmd)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		c.Stdin = os.Stdin
		c.Env = append(os.Environ(), "LOKAGO_WATCH=1")
		if err := c.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "watch: failed to start: %v\n", err)
			return
		}
		child = c
		go func(cmd *exec.Cmd) {
			if err := cmd.Wait(); err != nil {
				// normal on restart/interrupt
				fmt.Fprintf(os.Stderr, "watch: process exited: %v\n", err)
			}
		}(c)
	}

	stopChild := func() {
		childMu.Lock()
		defer childMu.Unlock()
		if child == nil || child.Process == nil {
			return
		}
		_ = killProcess(child)
		child = nil
	}

	restart := func(reason string) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Printf("\nwatch: change detected (%s), restarting...\n", reason)
		stopChild()
		startChild()
	}

	snapshot, err := scanWatchSnapshot(root)
	if err != nil {
		return err
	}
	startChild()

	ticker := time.NewTicker(opts.interval)
	defer ticker.Stop()
	defer stopChild()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\nwatch: stopping...")
			stopChild()
			return nil
		case <-ticker.C:
			next, err := scanWatchSnapshot(root)
			if err != nil {
				fmt.Fprintf(os.Stderr, "watch: scan error: %v\n", err)
				continue
			}
			if changed, reason := snapshotChanged(snapshot, next); changed {
				snapshot = next
				// small debounce to catch rapid editor writes
				time.Sleep(150 * time.Millisecond)
				if latest, err := scanWatchSnapshot(root); err == nil {
					snapshot = latest
				}
				restart(reason)
			}
		}
	}
}

func contextWithoutCancel(parent context.Context) context.Context {
	// Child process lifetime is managed manually so restarts don't inherit a canceled context.
	_ = parent
	return context.Background()
}

func buildWatchCommand(ctx context.Context, command string) *exec.Cmd {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		fields = []string{"go", "run", "."}
	}
	return exec.CommandContext(ctx, fields[0], fields[1:]...)
}

func killProcess(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	// Try graceful interrupt first on Unix; fallback to Kill.
	if err := cmd.Process.Signal(os.Interrupt); err == nil {
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
			return nil
		case <-time.After(1500 * time.Millisecond):
		}
	}
	return cmd.Process.Kill()
}

func scanWatchSnapshot(root string) (map[string]fileSig, error) {
	out := map[string]fileSig{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if shouldSkipWatchDir(name) {
				return filepath.SkipDir
			}
			return nil
		}
		if !shouldWatchFile(path) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		out[path] = fileSig{size: info.Size(), mod: info.ModTime().UnixNano()}
		return nil
	})
	return out, err
}

type fileSig struct {
	size int64
	mod  int64
}

func shouldSkipWatchDir(name string) bool {
	switch name {
	case ".git", "storage", "tmp", "vendor", "node_modules", ".commandcode", ".idea", ".vscode":
		return true
	default:
		return strings.HasPrefix(name, ".") && name != "."
	}
}

func shouldWatchFile(path string) bool {
	base := filepath.Base(path)
	switch base {
	case "go.mod", "go.sum", ".env":
		return true
	}
	switch strings.ToLower(filepath.Ext(base)) {
	case ".go", ".yaml", ".yml", ".html", ".css", ".js":
		return true
	default:
		return false
	}
}

func snapshotChanged(old, next map[string]fileSig) (bool, string) {
	if len(old) != len(next) {
		return true, "file added/removed"
	}
	for k, v := range next {
		ov, ok := old[k]
		if !ok {
			return true, filepath.Base(k)
		}
		if ov != v {
			return true, filepath.Base(k)
		}
	}
	return false, ""
}
