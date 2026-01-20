package cmd

import (
	"fmt"
	"github.com/v2fly/v2ray-core/v5"

	"github.com/spf13/cobra"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show current version of V2Ray",
	Long:  `Version prints the build information for V2Ray executables.`,
	Run:   runVersionCmd,
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func runVersionCmd(cmd *cobra.Command, args []string) {
	version := core.VersionStatement()
	for _, s := range version {
		fmt.Println(s)
	}
}
