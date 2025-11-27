package cmd

import (
	"fmt"
	"os"

	"github.com/avirajkhare/dock-ghost/internal/analyzer"
	"github.com/avirajkhare/dock-ghost/internal/db"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [run-id-1] [run-id-2]",
	Short: "Compare two container runs",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		id1, id2 := args[0], args[1]
		store, err := db.NewStore("dock-ghost.db")
		if err != nil {
			fmt.Printf("Error opening db: %v\n", err)
			return
		}
		defer store.Close()

		run1, err := store.GetRun(id1)
		if err != nil {
			fmt.Printf("Error getting run 1: %v\n", err)
			return
		}
		run2, err := store.GetRun(id2)
		if err != nil {
			fmt.Printf("Error getting run 2: %v\n", err)
			return
		}

		changes, err := analyzer.DiffConfigs(run1.Config, run2.Config)
		if err != nil {
			fmt.Printf("Error diffing configs: %v\n", err)
			return
		}

		if len(changes) == 0 {
			fmt.Println("No changes found.")
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.Header("Path", "Old", "New")

		for _, change := range changes {
			table.Append(
				change.Path,
				fmt.Sprintf("%v", change.Old),
				fmt.Sprintf("%v", change.New),
			)
		}
		table.Render()
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
}
