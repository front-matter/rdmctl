package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	dockerContext string
	composeFile   string
)

var rootCmd = &cobra.Command{
	Use:   "rdmctl",
	Short: "Remote InvenioRDM container control",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dockerContext, "context", "c", "", "Docker context name (required)")
	rootCmd.PersistentFlags().StringVarP(&composeFile, "file", "f", "compose.yaml", "Compose file")
	rootCmd.MarkPersistentFlagRequired("context")

	rootCmd.AddCommand(execCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(psCmd)
}
