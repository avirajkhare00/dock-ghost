package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/avirajkhare/dock-ghost/internal/db"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show crash history",
	Run: func(cmd *cobra.Command, args []string) {
		store, err := db.NewStore("dock-ghost.db")
		if err != nil {
			fmt.Printf("Error opening db: %v\n", err)
			return
		}
		defer store.Close()

		runs, err := store.GetRuns()
		if err != nil {
			fmt.Printf("Error getting runs: %v\n", err)
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.Header("ID", "Container", "Exit Code", "Error", "Time")

		for _, run := range runs {
			table.Append(
				run.ID,
				run.ContainerID,
				fmt.Sprintf("%d", run.ExitCode),
				run.ExitError,
				run.EndedAt.Format(time.RFC822),
			)
		}
		table.Render()
	},
}

func init() {
	rootCmd.AddCommand(historyCmd)
}
