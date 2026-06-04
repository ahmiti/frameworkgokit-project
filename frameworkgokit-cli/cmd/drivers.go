package cmd

import (
    "fmt"

    "github.com/spf13/cobra"
)

var driversCmd = &cobra.Command{
    Use:   "drivers",
    Short: "List available drivers",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println("Available FrameworkGokit drivers:\n")
        fmt.Println("📦 Database:")
        fmt.Println("  postgres, mysql, sqlite, mongodb, memory\n")
        fmt.Println("💾 Cache:")
        fmt.Println("  redis, memcached, memory\n")
        fmt.Println("📨 Queue:")
        fmt.Println("  kafka, rabbitmq, nats, redis-streams, memory\n")
        fmt.Println("💽 Storage:")
        fmt.Println("  s3, gcs, azureblob, local\n")
        fmt.Println("🔐 Secrets:")
        fmt.Println("  env, vault, aws-secrets-manager, gcp-secret-manager\n")
    },
}
