package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dcrespo1/todo-list-cli/internal/todo"

	"github.com/spf13/cobra"
)

var completeCmd = &cobra.Command{
	Use:   "complete [id or comma-separated list]",
	Short: "Mark one or more tasks as complete",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		idArg := args[0]
		parts := strings.Split(idArg, ",")
		var ids []int

		for _, p := range parts {
			p = strings.TrimSpace(p)
			id, err := strconv.Atoi(p)
			if err != nil {
				return fmt.Errorf("invalid task ID: %s", p)
			}
			ids = append(ids, id)
		}

		return todo.CompleteTasks(ids)
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
