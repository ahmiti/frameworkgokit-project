package cmd

import (
    "fmt"
    "os/exec"

    "github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
    Use:   "doctor",
    Short: "Verify the local environment",
    RunE: func(cmd *cobra.Command, args []string) error {
        checks := []struct {
            name  string
            check func() error
        }{
            {"Go version", checkGoVersion},
            {"Docker", checkDocker},
            {"Git", checkGit},
            {"Make", checkMake},
        }

        allPassed := true
        for _, c := range checks {
            fmt.Printf("Checking %s... ", c.name)
            if err := c.check(); err != nil {
                fmt.Printf("❌ %v\n", err)
                allPassed = false
            } else {
                fmt.Println("✅")
            }
        }

        if allPassed {
            fmt.Println("\n✅ All checks passed!")
        } else {
            fmt.Println("\n❌ Some checks failed.")
        }
        return nil
    },
}

func checkGoVersion() error {
    _, err := exec.LookPath("go")
    return err
}

func checkDocker() error {
    _, err := exec.LookPath("docker")
    return err
}

func checkGit() error {
    _, err := exec.LookPath("git")
    return err
}

func checkMake() error {
    _, err := exec.LookPath("make")
    return err
}
