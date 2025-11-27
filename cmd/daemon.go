package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/avirajkhare/dock-ghost/internal/daemon"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Start the dock-ghost daemon",
	Long:  `Starts the background daemon to listen for Docker events and record crash history.`,
	Run: func(cmd *cobra.Command, args []string) {
		// TODO: Make db path configurable
		d, err := daemon.NewDaemon("dock-ghost.db")
		if err != nil {
			log.Fatalf("Failed to create daemon: %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Handle signals
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigChan
			log.Println("Shutting down...")
			cancel()
		}()

		if err := d.Start(ctx); err != nil {
			log.Fatalf("Daemon error: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(daemonCmd)
}
