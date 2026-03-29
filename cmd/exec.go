package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var execCmd = &cobra.Command{
	Use:                "exec [service] [command...]",
	Short:              "Run a command in a running service container",
	Args:               cobra.MinimumNArgs(2),
	DisableFlagParsing: false,
	RunE: func(cmd *cobra.Command, args []string) error {
		service := args[0]
		command := args[1:]

		dockerArgs := []string{
			"--context", dockerContext,
			"compose", "--file", composeFile,
			"exec", service,
		}
		dockerArgs = append(dockerArgs, command...)

		c := exec.CommandContext(cmd.Context(), "docker", dockerArgs...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}
