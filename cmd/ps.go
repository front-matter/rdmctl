package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "List running containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := exec.CommandContext(cmd.Context(), "docker",
			"--context", dockerContext,
			"compose", "--file", composeFile,
			"ps",
		)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}
