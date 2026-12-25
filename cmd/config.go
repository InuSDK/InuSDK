/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure InuSDK preferences and settings",
}

// configCmd represents the config command
var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Configure InuSDK preferences and settings",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := args[1]

		// parsed, err :=

		viper.Set("preferences."+key, value)
		if err := viper.WriteConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}
		viper.WriteConfig()

		fmt.Printf("[Success] %s = %s", key, value)
	},
}

var validThemes = []string{"default", "mono", "minimal"}

// Need to finish the function parsing
// func parsePreferences(key, value string) (any, error) {
// 	switch key {
//
// 	}
// }

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetCmd)
}
