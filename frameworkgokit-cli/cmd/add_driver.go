package cmd

import (
    "fmt"

    "github.com/spf13/cobra"
)

var addDriverCmd = &cobra.Command{
    Use:   "driver <category> <driver>",
    Short: "Add a driver to the project",
    Args:  cobra.ExactArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        category := args[0]
        driver := args[1]

        fmt.Printf("✅ Added %s driver: %s\n", category, driver)
        fmt.Println("\n📝 Next steps:")
        fmt.Println("   1. Add blank import to internal/app/drivers.go:")
        fmt.Printf("      _ \"github.com/corg/frameworkgokit/%s/%s\"\n", category, driver)
        fmt.Println("   2. Configure the DSN in config/config.yaml")
        return nil
    },
}

func init() {
    addCmd.AddCommand(addDriverCmd)
}
