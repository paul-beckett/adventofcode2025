package cmd

import (
	"aoc2025/cmd/aoc2015"
	"aoc2025/cmd/aoc2016"
	"aoc2025/cmd/aoc2024"
	"aoc2025/cmd/aoc2025"
	"aoc2025/cmd/aoc2026"
	"fmt"

	"github.com/spf13/cobra"
)

var subCommands = []*cobra.Command{
	aoc2026.NewCommand(),
	aoc2025.NewCommand(),
	aoc2024.NewCommand(),
	aoc2015.NewCommand(),
	aoc2016.NewCommand(),
}

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:     "aoc",
		Example: "go run main.go aoc2025 day01",
		Run: func(cmd *cobra.Command, args []string) {
			for _, subCommand := range subCommands {
				fmt.Printf("running %s:\n", subCommand.Name())
				subCommand.Run(cmd, args)
			}
		},
	}
	for _, subCommand := range subCommands {
		root.AddCommand(subCommand)
	}

	return root
}
