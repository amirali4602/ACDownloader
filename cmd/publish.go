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
	publishFFprobePath       string
	publishContainer         string
	publishVideoStreams      int
	publishAudioStreams      int
	publishSubtitleStreams   int
	publishDataStreams       int
	publishAttachmentStreams int
	publishMinDuration       time.Duration
	publishMaxDuration       time.Duration
	publishOverwrite         bool
	publishMaxBytes          int64
)

var publishMPCmd = &cobra.Command{
	Use:   "publish-mp4 <recording-directory> <candidate-relative-path> <destination>",
	Short: "Publish a validated, byte-preserving copy of one plan-authorized MP4",
	Long: "Rebuild the local inspection plan, validate its single authorized MP4, " +
		"copy the original bytes to a temporary output, verify the copy and validate it " +
		"before atomic publication. Source assets are never modified. No FFmpeg is run.",
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		streamCounts := make(map[string]int)
		for _, flag := range []struct {
			name  string
			kind  string
			value int
		}{
			{name: "expect-video", kind: "video", value: publishVideoStreams},
			{name: "expect-audio", kind: "audio", value: publishAudioStreams},
			{name: "expect-subtitle", kind: "subtitle", value: publishSubtitleStreams},
			{name: "expect-data", kind: "data", value: publishDataStreams},
			{name: "expect-attachment", kind: "attachment", value: publishAttachmentStreams},
		} {
			if cmd.Flags().Changed(flag.name) {
				streamCounts[flag.kind] = flag.value
			}
		}

		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Minute)
		defer cancel()
		report, err := app.NewPublishService().PublishMP4(ctx, app.PublishRequest{
			Directory:     args[0],
			CandidatePath: args[1],
			Destination:   args[2],
			FFprobe:       recording.FFprobeOptions{Executable: publishFFprobePath},
			Expectation: media.OutputExpectation{
				Container:    publishContainer,
				StreamCounts: streamCounts,
				MinDuration:  publishMinDuration,
				MaxDuration:  publishMaxDuration,
			},
			Overwrite: publishOverwrite,
			MaxBytes:  publishMaxBytes,
		})
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			return errors.New("could not write publication report")
		}
		if len(report.Diagnostics) > 0 {
			return fmt.Errorf("publication completed with %d diagnostic(s)", len(report.Diagnostics))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(publishMPCmd)
	flags := publishMPCmd.Flags()
	flags.StringVar(&publishFFprobePath, "ffprobe", "", "Path to the FFprobe executable (defaults to ffprobe on PATH)")
	flags.StringVar(&publishContainer, "container", "", "Expected source and output container (must be mp4)")
	flags.IntVar(&publishVideoStreams, "expect-video", -1, "Expected number of video streams")
	flags.IntVar(&publishAudioStreams, "expect-audio", -1, "Expected number of audio streams")
	flags.IntVar(&publishSubtitleStreams, "expect-subtitle", -1, "Expected number of subtitle streams")
	flags.IntVar(&publishDataStreams, "expect-data", -1, "Expected number of data streams")
	flags.IntVar(&publishAttachmentStreams, "expect-attachment", -1, "Expected number of attachment streams")
	flags.DurationVar(&publishMinDuration, "min-duration", 0, "Optional minimum expected duration (for example 10m)")
	flags.DurationVar(&publishMaxDuration, "max-duration", 0, "Optional maximum expected duration (for example 2h)")
	flags.BoolVar(&publishOverwrite, "overwrite", false, "Atomically replace an existing regular-file destination")
	flags.Int64Var(&publishMaxBytes, "max-bytes", 0, "Maximum source size in bytes (defaults to a bounded 32 GiB)")
	_ = publishMPCmd.MarkFlagRequired("container")
}
