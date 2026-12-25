/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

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

		parsed, err := parsePreferences(key, value)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}

		viper.Set("preferences."+key, parsed)
		if err := viper.WriteConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}
		viper.WriteConfig()

		fmt.Printf("[Success] %s = %s", key, parsed)
	},
}

var validThemes = []string{"default", "mono", "minimal"}

func parsePreferences(key, value string) (any, error) {
	switch key {
	case "theme":
		if !slices.Contains(validThemes, value) {
			return nil, fmt.Errorf("Invalid theme %q, choose one of: %s", value, strings.Join(validThemes, ", "))
		}
		return value, nil
	case "quiet", "no_emoji", "auto_confirm":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf("%s must be true or false", key)
		}
		return b, nil
	default:
		return nil, fmt.Errorf("Unknown preferences %q", key)
	}
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetCmd)
}
