package recording

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// MediaInspectionSchemaVersion versions the normalized media inspection report.
	MediaInspectionSchemaVersion = 1
	defaultFFprobeTimeout        = 30 * time.Second
	maxFFprobeTimeout            = 5 * time.Minute
	defaultFFprobeMaxOutputBytes = 8 << 20
	maxFFprobeOutputBytes        = 64 << 20
)

var (
	ErrMediaPathEmpty        = errors.New("media path is empty")
	ErrMediaPathNotLocal     = errors.New("media path must be local")
	ErrMediaFileNotRegular   = errors.New("media path is not a regular file")
	ErrFFprobeNotFound       = errors.New("ffprobe executable not found")
	ErrFFprobeFailed         = errors.New("ffprobe process failed")
	ErrFFprobeInvalidJSON    = errors.New("ffprobe returned invalid JSON")
	ErrFFprobeOutputTooLarge = errors.New("ffprobe output exceeded the configured limit")
	ErrFFprobeTimeout        = errors.New("ffprobe execution timed out")
)

// FFprobeOptions controls local FFprobe execution. Zero values select safe defaults.
type FFprobeOptions struct {
	Executable     string
	Timeout        time.Duration
	MaxOutputBytes int64
}

// MediaInspection is a deterministic, allowlisted summary of a local media file.
type MediaInspection struct {
	SchemaVersion int           `json:"schema_version"`
	Format        MediaFormat   `json:"format"`
	Streams       []MediaStream `json:"streams"`
}

// MediaFormat contains selected container-level fields. Numeric values are
// retained as strings because FFprobe emits decimal values as strings and may
// report "N/A"; the field names define their units.
type MediaFormat struct {
	Name                 string  `json:"name,omitempty"`
	LongName             string  `json:"long_name,omitempty"`
	StreamCount          *int    `json:"stream_count,omitempty"`
	StartTimeSeconds     *string `json:"start_time_seconds,omitempty"`
	DurationSeconds      *string `json:"duration_seconds,omitempty"`
	SizeBytes            *string `json:"size_bytes,omitempty"`
	BitrateBitsPerSecond *string `json:"bitrate_bits_per_second,omitempty"`
}

// MediaStream contains selected codec, format and timing facts for one stream.
// Frame-rate and time-base values are preserved as FFprobe rational strings.
type MediaStream struct {
	Index                int     `json:"index"`
	CodecType            string  `json:"codec_type,omitempty"`
	CodecName            string  `json:"codec_name,omitempty"`
	Profile              string  `json:"profile,omitempty"`
	WidthPixels          *int    `json:"width_pixels,omitempty"`
	HeightPixels         *int    `json:"height_pixels,omitempty"`
	PixelFormat          string  `json:"pixel_format,omitempty"`
	SampleFormat         string  `json:"sample_format,omitempty"`
	SampleRateHz         *string `json:"sample_rate_hz,omitempty"`
	Channels             *int    `json:"channels,omitempty"`
	ChannelLayout        string  `json:"channel_layout,omitempty"`
	AverageFrameRate     string  `json:"average_frame_rate,omitempty"`
	NominalFrameRate     string  `json:"nominal_frame_rate,omitempty"`
	TimeBase             string  `json:"time_base,omitempty"`
	StartTimeSeconds     *string `json:"start_time_seconds,omitempty"`
	DurationSeconds      *string `json:"duration_seconds,omitempty"`
	BitrateBitsPerSecond *string `json:"bitrate_bits_per_second,omitempty"`
}

type ffprobeDocument struct {
	Format *struct {
		Name      string  `json:"format_name"`
		LongName  string  `json:"format_long_name"`
		Streams   *int    `json:"nb_streams"`
		StartTime *string `json:"start_time"`
		Duration  *string `json:"duration"`
		Size      *string `json:"size"`
		Bitrate   *string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		Index         int     `json:"index"`
		CodecType     string  `json:"codec_type"`
		CodecName     string  `json:"codec_name"`
		Profile       string  `json:"profile"`
		Width         *int    `json:"width"`
		Height        *int    `json:"height"`
		PixelFormat   string  `json:"pix_fmt"`
		SampleFormat  string  `json:"sample_fmt"`
		SampleRate    *string `json:"sample_rate"`
		Channels      *int    `json:"channels"`
		ChannelLayout string  `json:"channel_layout"`
		AverageRate   string  `json:"avg_frame_rate"`
		NominalRate   string  `json:"r_frame_rate"`
		TimeBase      string  `json:"time_base"`
		StartTime     *string `json:"start_time"`
		Duration      *string `json:"duration"`
		Bitrate       *string `json:"bit_rate"`
	} `json:"streams"`
}

type boundedBuffer struct {
	buffer bytes.Buffer
	limit  int64
}

type boundedDiscard struct {
	written int64
	limit   int64
}

func (d *boundedDiscard) Write(p []byte) (int, error) {
	remaining := d.limit - d.written
	if remaining <= 0 {
		return 0, ErrFFprobeOutputTooLarge
	}
	if int64(len(p)) > remaining {
		d.written += remaining
		return int(remaining), ErrFFprobeOutputTooLarge
	}
	d.written += int64(len(p))
	return len(p), nil
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	remaining := b.limit - int64(b.buffer.Len())
	if remaining <= 0 {
		return 0, ErrFFprobeOutputTooLarge
	}
	if int64(len(p)) > remaining {
		_, _ = b.buffer.Write(p[:remaining])
		return int(remaining), ErrFFprobeOutputTooLarge
	}
	return b.buffer.Write(p)
}

// InspectMedia invokes FFprobe against an existing local regular file. It never
// fetches URLs or modifies the source file. Only allowlisted JSON fields are
// copied into the returned report; arbitrary tags and raw process output are
// deliberately discarded.
func InspectMedia(ctx context.Context, sourcePath string, options FFprobeOptions) (MediaInspection, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if sourcePath == "" {
		return MediaInspection{}, ErrMediaPathEmpty
	}
	if filepath.Clean(sourcePath) == "." || strings.Contains(sourcePath, "://") {
		return MediaInspection{}, ErrMediaPathNotLocal
	}
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return MediaInspection{}, fmt.Errorf("inspect local media file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return MediaInspection{}, ErrMediaFileNotRegular
	}
	absolutePath, err := filepath.Abs(sourcePath)
	if err != nil {
		return MediaInspection{}, fmt.Errorf("resolve local media path: %w", err)
	}

	executable := options.Executable
	if executable == "" {
		executable, err = exec.LookPath("ffprobe")
		if err != nil {
			return MediaInspection{}, ErrFFprobeNotFound
		}
	}
	timeout := options.Timeout
	if timeout <= 0 {
		timeout = defaultFFprobeTimeout
	}
	if timeout > maxFFprobeTimeout {
		timeout = maxFFprobeTimeout
	}
	maxOutput := options.MaxOutputBytes
	if maxOutput <= 0 {
		maxOutput = defaultFFprobeMaxOutputBytes
	}
	if maxOutput > maxFFprobeOutputBytes {
		maxOutput = maxFFprobeOutputBytes
	}

	commandContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	const formatEntries = "format=format_name,format_long_name,nb_streams,start_time,duration,size,bit_rate:"
	const streamEntries = "stream=index,codec_type,codec_name,profile,width,height,pix_fmt,sample_fmt," +
		"sample_rate,channels,channel_layout,avg_frame_rate,r_frame_rate,time_base,start_time,duration,bit_rate"
	command := exec.CommandContext(
		commandContext,
		executable,
		"-v", "error",
		"-show_entries", formatEntries+streamEntries,
		"-of", "json",
		"-i", absolutePath,
	)
	stdout := &boundedBuffer{limit: maxOutput}
	stderr := &boundedDiscard{limit: maxOutput}
	command.Stdout = stdout
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		if errors.Is(err, ErrFFprobeOutputTooLarge) ||
			stdout.buffer.Len() >= int(maxOutput) ||
			stderr.written >= maxOutput {
			return MediaInspection{}, ErrFFprobeOutputTooLarge
		}
		if errors.Is(commandContext.Err(), context.DeadlineExceeded) {
			return MediaInspection{}, ErrFFprobeTimeout
		}
		if errors.Is(commandContext.Err(), context.Canceled) {
			return MediaInspection{}, commandContext.Err()
		}
		var executableError *exec.Error
		if errors.Is(err, os.ErrNotExist) ||
			(errors.As(err, &executableError) && errors.Is(executableError.Err, exec.ErrNotFound)) {
			return MediaInspection{}, ErrFFprobeNotFound
		}
		return MediaInspection{}, ErrFFprobeFailed
	}

	var document ffprobeDocument
	decoder := json.NewDecoder(bytes.NewReader(stdout.buffer.Bytes()))
	if err := decoder.Decode(&document); err != nil {
		return MediaInspection{}, ErrFFprobeInvalidJSON
	}
	if document.Format == nil && document.Streams == nil {
		return MediaInspection{}, ErrFFprobeInvalidJSON
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return MediaInspection{}, ErrFFprobeInvalidJSON
	}

	inspection := MediaInspection{
		SchemaVersion: MediaInspectionSchemaVersion,
		Streams:       make([]MediaStream, 0, len(document.Streams)),
	}
	if document.Format != nil {
		inspection.Format = MediaFormat{
			Name:                 document.Format.Name,
			LongName:             document.Format.LongName,
			StreamCount:          document.Format.Streams,
			StartTimeSeconds:     document.Format.StartTime,
			DurationSeconds:      document.Format.Duration,
			SizeBytes:            document.Format.Size,
			BitrateBitsPerSecond: document.Format.Bitrate,
		}
	}
	for _, stream := range document.Streams {
		inspection.Streams = append(inspection.Streams, MediaStream{
			Index:                stream.Index,
			CodecType:            stream.CodecType,
			CodecName:            stream.CodecName,
			Profile:              stream.Profile,
			WidthPixels:          stream.Width,
			HeightPixels:         stream.Height,
			PixelFormat:          stream.PixelFormat,
			SampleFormat:         stream.SampleFormat,
			SampleRateHz:         stream.SampleRate,
			Channels:             stream.Channels,
			ChannelLayout:        stream.ChannelLayout,
			AverageFrameRate:     stream.AverageRate,
			NominalFrameRate:     stream.NominalRate,
			TimeBase:             stream.TimeBase,
			StartTimeSeconds:     stream.StartTime,
			DurationSeconds:      stream.Duration,
			BitrateBitsPerSecond: stream.Bitrate,
		})
	}
	sort.SliceStable(inspection.Streams, func(i, j int) bool {
		return inspection.Streams[i].Index < inspection.Streams[j].Index
	})
	return inspection, nil
}
