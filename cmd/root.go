package cmd

import (
	"fmt" 
	"os"
	"github.com/spf13/cobra"
	)

	var rootCmd = &cobra.Command{
    Use:   "task-cli",
    Short: "A simple task manager built in Go",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println("Welcome to Task CLI!")
    },
}

func Execute(){
err := rootCmd.Execute()
if err != nil {
	fmt.Println(err)
	os.Exit(1)
}
}