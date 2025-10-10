package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  `Print version information for imposition-cli`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("imposition-cli version %s\n", rootCmd.Version)
		fmt.Println("Build with Go", "1.21+")
		fmt.Println("https://github.com/samdwyer/imposition-cli")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
