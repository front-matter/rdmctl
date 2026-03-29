package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var (
	follow bool
	tail   string
)

var logsCmd = &cobra.Command{
	Use:   "logs [service]",
	Short: "Fetch logs from a service container",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dockerArgs := []string{
			"--context", dockerContext,
			"compose", "--file", composeFile,
			"logs",
		}
		if follow {
			dockerArgs = append(dockerArgs, "--follow")
		}
		if tail != "" {
			dockerArgs = append(dockerArgs, "--tail", tail)
		}
		dockerArgs = append(dockerArgs, args[0])

		c := exec.CommandContext(cmd.Context(), "docker", dockerArgs...)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}

func init() {
	logsCmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	logsCmd.Flags().StringVar(&tail, "tail", "100", "Number of lines from end")
}
