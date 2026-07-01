package main

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "tempe",
	Short: "Tempe is a code scaffolding tool for Go projects.",

	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
