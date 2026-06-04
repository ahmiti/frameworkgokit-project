package cmd

import (
    "fmt"

    "github.com/spf13/cobra"
)

var version = "1.0.0"

var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Print the version number",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Printf("FrameworkGokit CLI version %s\n", version)
    },
}
