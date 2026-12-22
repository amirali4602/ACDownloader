package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

var ffprobePathFlag string

var inspectCmd = &cobra.Command{
	Use:   "inspect <recording-directory>",
	Short: "Inspect an existing local Adobe Connect recording",
	Long: "Build a read-only JSON report of local assets, recognized XML evidence, " +
		"FFprobe media facts, evidence correlation and the current processing plan.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		service := app.NewInspectService()
		ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
		defer cancel()
		report, err := service.Inspect(ctx, app.InspectRequest{
			Directory: args[0],
			FFprobe: recording.FFprobeOptions{
			Executable: ffprobePathFlag,
		},
		})
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return errors.New("could not write inspection report")
		}
		if len(report.Diagnostics) > 0 {
			return fmt.Errorf("inspection completed with %d diagnostic(s)", len(report.Diagnostics))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(inspectCmd)
	inspectCmd.Flags().StringVar(
		&ffprobePathFlag,
		"ffprobe",
		"",
		"Path to the FFprobe executable (defaults to ffprobe on PATH)",
	)
}
