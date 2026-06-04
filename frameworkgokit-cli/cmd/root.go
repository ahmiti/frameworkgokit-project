package cmd

import (
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "frameworkgokit",
    Short: "FrameworkGokit - Go microservices platform",
    Long:  "FrameworkGokit is a platform for building Go services with standardized infrastructure.",
}

func Execute() error {
    return rootCmd.Execute()
}

func init() {
    rootCmd.AddCommand(newCmd)
    rootCmd.AddCommand(addCmd)
    rootCmd.AddCommand(versionCmd)
    rootCmd.AddCommand(doctorCmd)
    rootCmd.AddCommand(driversCmd)
}
