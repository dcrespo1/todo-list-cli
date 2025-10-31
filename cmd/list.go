package cmd

import (
	"github.com/dcrespo1/todo-list-cli/internal/todo"

	"github.com/spf13/cobra"
)

var showAll bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List your tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		return todo.ListTasks(showAll)
	},
}

func init() {
	listCmd.Flags().BoolVarP(&showAll, "all", "a", false, "Show all tasks (including completed)")
	rootCmd.AddCommand(listCmd)
}
