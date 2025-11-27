package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/avirajkhare/dock-ghost/internal/db"
	"github.com/avirajkhare/dock-ghost/internal/model"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var timelineCmd = &cobra.Command{
	Use:   "timeline [container-name]",
	Short: "Show lifecycle timeline",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if !strings.HasPrefix(name, "/") {
			name = "/" + name
		}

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

		var targetRuns []model.Run
		for _, r := range runs {
			if r.ContainerName == name {
				targetRuns = append(targetRuns, r)
			}
		}

		sort.Slice(targetRuns, func(i, j int) bool {
			return targetRuns[i].StartedAt.Before(targetRuns[j].StartedAt)
		})

		green := color.New(color.FgGreen).SprintFunc()
		red := color.New(color.FgRed).SprintFunc()
		yellow := color.New(color.FgYellow).SprintFunc()

		for _, r := range targetRuns {
			fmt.Printf("[%s] %s\n", r.StartedAt.Format("15:04:05"), green("Start"))

			duration := r.EndedAt.Sub(r.StartedAt)
			exitMsg := fmt.Sprintf("Exited with code %d after %s", r.ExitCode, duration)
			if r.ExitCode != 0 {
				fmt.Printf("[%s] %s\n", r.EndedAt.Format("15:04:05"), red(exitMsg))
			} else {
				fmt.Printf("[%s] %s\n", r.EndedAt.Format("15:04:05"), yellow(exitMsg))
			}
			if r.ExitError != "" {
				fmt.Printf("           %s\n", red(r.ExitError))
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(timelineCmd)
}
