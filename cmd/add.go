package cmd

import (
	"fmt"

	"github.com/dcrespo1/todo-list-cli/internal/todo"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		if err := todo.AddTask(title); err != nil {
			return err
		}
		fmt.Println("✅ Task added successfully!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
