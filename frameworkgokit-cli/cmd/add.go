package cmd

import (
    "github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
    Use:   "add",
    Short: "Add a new file to an existing project",
    Long:  "Add a new handler, usecase, domain, repository, migration, or driver",
}
