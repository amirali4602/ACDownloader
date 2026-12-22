package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

var (
	validateFFprobePath       string
	validateContainer         string
	validateVideoStreams      int
	validateAudioStreams      int
	validateSubtitleStreams   int
	validateDataStreams       int
	validateAttachmentStreams int
	validateMinDuration       time.Duration
	validateMaxDuration       time.Duration
)

var validateCmd = &cobra.Command{
	Use:   "validate <recording-directory> <candidate-relative-path>",
	Short: "Validate an existing plan-authorized MP4 without modifying it",
	Long: "Validate one unambiguous MP4 selected by the current inspection plan. " +
		"Container and stream-count expectations must be supplied explicitly. " +
		"This command is read-only and never runs FFmpeg.",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		streamCounts := make(map[string]int)
		for _, flag := range []struct {
			name  string
			kind  string
			value int
		}{
			{name: "expect-video", kind: "video", value: validateVideoStreams},
			{name: "expect-audio", kind: "audio", value: validateAudioStreams},
			{name: "expect-subtitle", kind: "subtitle", value: validateSubtitleStreams},
			{name: "expect-data", kind: "data", value: validateDataStreams},
			{name: "expect-attachment", kind: "attachment", value: validateAttachmentStreams},
		} {
			if cmd.Flags().Changed(flag.name) {
				streamCounts[flag.kind] = flag.value
			}
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
		defer cancel()
		report, err := app.NewValidateService().Validate(ctx, app.ValidateRequest{
			Directory:     args[0],
			CandidatePath: args[1],
			FFprobe:       recording.FFprobeOptions{Executable: validateFFprobePath},
			Expectation: media.OutputExpectation{
				Container:    validateContainer,
				StreamCounts: streamCounts,
				MinDuration:  validateMinDuration,
				MaxDuration:  validateMaxDuration,
			},
		})
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return errors.New("could not write validation report")
		}
		if len(report.Diagnostics) > 0 {
			return fmt.Errorf("validation completed with %d diagnostic(s)", len(report.Diagnostics))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
	flags := validateCmd.Flags()
	flags.StringVar(&validateFFprobePath, "ffprobe", "", "Path to the FFprobe executable (defaults to ffprobe on PATH)")
	flags.StringVar(&validateContainer, "container", "", "Expected output container (must be mp4)")
	flags.IntVar(&validateVideoStreams, "expect-video", -1, "Expected number of video streams")
	flags.IntVar(&validateAudioStreams, "expect-audio", -1, "Expected number of audio streams")
	flags.IntVar(&validateSubtitleStreams, "expect-subtitle", -1, "Expected number of subtitle streams")
	flags.IntVar(&validateDataStreams, "expect-data", -1, "Expected number of data streams")
	flags.IntVar(&validateAttachmentStreams, "expect-attachment", -1, "Expected number of attachment streams")
	flags.DurationVar(&validateMinDuration, "min-duration", 0, "Optional minimum expected duration (for example 10m)")
	flags.DurationVar(&validateMaxDuration, "max-duration", 0, "Optional maximum expected duration (for example 2h)")
	_ = validateCmd.MarkFlagRequired("container")
}
