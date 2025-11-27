package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/avirajkhare/dock-ghost/internal/db"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var inspectCmd = &cobra.Command{
	Use:   "inspect [run-id]",
	Short: "Inspect a specific crash run",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runID := args[0]
		store, err := db.NewStore("dock-ghost.db")
		if err != nil {
			fmt.Printf("Error opening db: %v\n", err)
			return
		}
		defer store.Close()

		run, err := store.GetRun(runID)
		if err != nil {
			fmt.Printf("Error getting run: %v\n", err)
			return
		}

		bold := color.New(color.Bold).SprintFunc()
		red := color.New(color.FgRed).SprintFunc()

		fmt.Printf("%s: %s\n", bold("Run ID"), run.ID)
		fmt.Printf("%s: %s\n", bold("Container"), run.ContainerID)
		fmt.Printf("%s: %d\n", bold("Exit Code"), run.ExitCode)
		if run.ExitError != "" {
			fmt.Printf("%s: %s\n", bold("Error"), red(run.ExitError))
		}
		fmt.Printf("%s: %s\n", bold("Started"), run.StartedAt)
		fmt.Printf("%s: %s\n", bold("Ended"), run.EndedAt)

		fmt.Println(bold("\nConfig Snapshot:"))
		var config map[string]interface{}
		if err := json.Unmarshal([]byte(run.Config), &config); err == nil {
			pretty, _ := json.MarshalIndent(config, "", "  ")
			fmt.Println(string(pretty))
		} else {
			fmt.Println(run.Config)
		}
	},
}

func init() {
	rootCmd.AddCommand(inspectCmd)
}
