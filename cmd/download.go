package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/mp4box"
	"github.com/amirali4602/ACDownloader/internal/version"
)

var (
	outputDirFlag string
	sessionFlag   string
	urlFileFlag   string
	overwriteFlag bool
)

// makeProgressCallback creates a progress callback that logs at 10% intervals.
// The recordingID identifies which recording is being downloaded.
func makeProgressCallback(recordingID string, logger interface {
	Info(msg any, keyvals ...any)
}) downloader.ProgressCallback {
	var lastPercent int64 = -1
	first := true
	return func(downloaded, total int64) {
		if total <= 0 {
			return
		}
		percent := (downloaded * 100) / total
		// Log immediately on first progress callback, then every 10% increment
		if first || percent/10 > lastPercent/10 {
			first = false
			lastPercent = percent
			downloadedMB := float64(downloaded) / (1024 * 1024)
			totalMB := float64(total) / (1024 * 1024)
			msg := fmt.Sprintf("video download: %d%% (%.1f/%.1f MB)", percent, downloadedMB, totalMB)
			logger.Info(msg, "recording", recordingID)
		}
	}
}

func init() {
	rootCmd.AddCommand(downloadCmd)

	// Download-specific flags
	downloadCmd.Flags().StringVarP(
		&outputDirFlag,
		"output",
		"o",
		"",
		"Output directory (defaults to current working directory)",
	)
	downloadCmd.Flags().StringVar(
		&sessionFlag,
		"session",
		"",
		"BREEZESESSION token to access private recordings",
	)
	downloadCmd.Flags().StringVarP(&urlFileFlag, "file", "f", "", "Path to a text file containing URLs (one per line)")
	downloadCmd.Flags().BoolVarP(
		&overwriteFlag,
		"overwrite",
		"y",
		false,
		"Overwrite existing directories without prompting",
	)
}

// formatBytes converts bytes to human readable format.
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

var downloadCmd = &cobra.Command{
	Use:   "download [recording-urls...]",
	Short: "Download one or more Adobe Connect recordings",
	Long: `Download one or more Adobe Connect recordings.

URLs can be provided:
  - As command line arguments (space-separated)
  - From a text file using --file/-f (one URL per line)
  - Or both combined

Examples:
  adobeconnectdl download https://example.com/recording1
  adobeconnectdl download https://example.com/recording1 https://example.com/recording2
  adobeconnectdl download -f urls.txt
  adobeconnectdl download -y https://example.com/recording1  # overwrite existing`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Collect all URLs from args and file
		urls := make([]string, 0)

		// Helper to clean backslashes from URLs
		cleanURL := func(s string) string {
			return strings.ReplaceAll(s, "\\", "")
		}

		// Add URLs from command line arguments (clean backslashes)
		for _, a := range args {
			if a == "" {
				continue
			}
			urls = append(urls, cleanURL(a))
		}

		// Add URLs from file if specified (clean backslashes)
		if urlFileFlag != "" {
			fileURLs, err := readURLsFromFile(urlFileFlag)
			if err != nil {
				return fmt.Errorf("failed to read URLs from file: %w", err)
			}
			for _, u := range fileURLs {
				if u == "" {
					continue
				}
				urls = append(urls, cleanURL(u))
			}
		}

		// Validate we have at least one URL
		if len(urls) == 0 {
			return errors.New("no URLs provided. Specify URLs as arguments or use --file/-f")
		}

		// Remove duplicates while preserving order
		urls = deduplicateURLs(urls)

		// Display version banner
		fmt.Println()
		fmt.Println("╭──────────────────────────────────────╮")
		fmt.Printf("│  🎬 adobeconnectdl %-18s│\n", version.Version)
		fmt.Println("╰──────────────────────────────────────╯")
		fmt.Println()

		Logger.Info("starting batch download", "count", len(urls))

		// Try to locate MP4Box for subtitle embedding
		var mp4boxRunner *mp4box.Runner
		if runner, err := mp4box.New(""); err == nil {
			mp4boxRunner = runner
			Logger.Info("MP4Box located", "path", runner.Path())
		} else {
			Logger.Warn("MP4Box not available, subtitles will not be embedded")
		}

		// Track results
		var successful, failed int
		var failedURLs []string
		var totalBytes int64
		batchStartTime := time.Now()

		// Determine output directory
		outputDir := outputDirFlag
		if outputDir == "" {
			var err error
			outputDir, err = os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current directory: %w", err)
			}
		}

		// Create HTTP client with optimized transport for concurrent downloads
		// - MaxIdleConns: Total maximum idle connections across all hosts
		// - MaxIdleConnsPerHost: Maximum idle connections per host (important for concurrent downloads from same server)
		// - MaxConnsPerHost: Maximum total connections per host (0 = unlimited)
		// - IdleConnTimeout: How long idle connections remain in the pool
		// Higher values improve performance for concurrent downloads from the same Adobe Connect server
		transport := &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20, // Allow more concurrent connections to same host
			MaxConnsPerHost:     0,  // No limit on total connections per host
			IdleConnTimeout:     90 * time.Second,
			DisableCompression:  true, // Disable for large binary files (already compressed)
		}
		client := &http.Client{
			Timeout:   0, // No timeout for large downloads
			Transport: transport,
		}

		// Create shared download pool for all recordings
		// This allows MP4, ZIP, and document downloads to share workers across recordings
		poolConfig := downloader.PoolConfig{
			NumWorkers: 12,   // Match maxConcurrentRecordings for optimal throughput
			QueueSize:  1000, // Large queue to handle bursts
			Logger:     Logger,
		}
		pool := downloader.NewDownloadPool(client, poolConfig)
		pool.Start()
		defer pool.Stop()

		dl := downloader.NewWithPool(client, pool)
		store, err := openJobsStore()
		if err != nil {
			return errors.New("could not initialize job history")
		}
		service, err := app.NewTrackedDownloadService(dl, store, nil)
		if err != nil {
			return err
		}

		// Use the shared application service for non-interactive concurrent batches.
		// The sequential path retains the existing interactive overwrite prompt.
		if len(urls) > 1 && overwriteFlag {
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Minute)
			batch, batchErr := service.DownloadBatch(ctx, app.DownloadRequest{
				URLs:        urls,
				Concurrency: 12,
				Options: downloader.Options{
					OutputDir: outputDir,
					Session:   sessionFlag,
					Log:       Logger,
					Overwrite: true,
					MP4Box:    mp4boxRunner,
				},
				ProgressFor: func(index int, _ string) downloader.ProgressCallback {
					return makeProgressCallback(fmt.Sprintf("%d/%d", index+1, len(urls)), Logger)
				},
			})
			cancel()
			for _, item := range batch.Items {
				if item.Err != nil {
					Logger.Error(
						"failed to download recording",
						"job_id", item.JobID,
						"index", item.Index+1,
						"error_type", fmt.Sprintf("%T", item.Err),
					)
					failed++
					failedURLs = append(failedURLs, safeURLForLog(item.URL))
					continue
				}
				Logger.Info(
					"download complete",
					"job_id", item.JobID,
					"title", item.Result.Title,
					"location", item.Result.RootDir,
				)
				for _, warning := range item.Result.Warnings {
					Logger.Warn(warning)
				}
				fmt.Fprintf(
					cmd.OutOrStdout(),
					"\n\033[32m✓\033[0m Saved recording %q to %s\n",
					item.Result.Title,
					item.Result.RootDir,
				)
				successful++
			}
			if batchErr != nil {
				Logger.Warn("one or more recordings failed in the batch", "failed_count", failed)
			}
		} else {
			// Sequential processing (single URL or interactive overwrite mode).
			promptReader := bufio.NewReader(os.Stdin)
			for i, rawURL := range urls {
				Logger.Info(
					fmt.Sprintf("processing recording %d/%d", i+1, len(urls)),
					"url", safeURLForLog(rawURL),
				)
				recordingID := fmt.Sprintf("%d/%d", i+1, len(urls))
				opts := downloader.Options{
					OutputDir:  outputDir,
					Session:    sessionFlag,
					Log:        Logger,
					Overwrite:  overwriteFlag,
					MP4Box:     mp4boxRunner,
					OnProgress: makeProgressCallback(recordingID, Logger),
				}
				ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Minute)
				result, skipped, err := downloadOneWithOverwrite(
					ctx,
					service,
					rawURL,
					opts,
					promptReader,
					cmd.OutOrStdout(),
				)
				cancel()
				if skipped {
					Logger.Info("skipping recording", "url", safeURLForLog(rawURL))
					continue
				}
				if err != nil {
					Logger.Error(
						"failed to download recording",
						"url", safeURLForLog(rawURL),
						"error_type", fmt.Sprintf("%T", err),
					)
					failed++
					failedURLs = append(failedURLs, safeURLForLog(rawURL))
					continue
				}
				Logger.Info("download complete", "title", result.Title, "location", result.RootDir)
				if result.MP4Path != "" {
					Logger.Info("video saved", "path", result.MP4Path)
				}
				if result.ZipPath != "" {
					Logger.Debug("zip saved", "path", result.ZipPath)
				}
				for _, warning := range result.Warnings {
					Logger.Warn(warning)
				}
				fmt.Fprintf(
					cmd.OutOrStdout(),
					"\n\033[32m✓\033[0m Saved recording %q to %s\n",
					result.Title,
					result.RootDir,
				)
				successful++
			}
		}
		batchDuration := time.Since(batchStartTime)

		// Print summary
		fmt.Fprintf(cmd.OutOrStdout(), "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		successColor := "\033[32m" // green
		failColor := "\033[0m"     // default (no color if 0)
		if failed > 0 {
			failColor = "\033[31m" // red
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Download Summary: %s%d %s\033[0m, %s%d %s\033[0m\n",
			successColor, successful, "successful", failColor, failed, "failed")

		// Always show detailed stats
		fmt.Fprintf(cmd.OutOrStdout(), "\n📊 Download Statistics:\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Total batch time: %s\n", batchDuration.Round(time.Millisecond))
		if totalBytes > 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "  Total data: %s\n", formatBytes(totalBytes))
			avgSpeed := float64(totalBytes) / batchDuration.Seconds() / 1024 / 1024
			fmt.Fprintf(cmd.OutOrStdout(), "  Average speed: %.2f MB/s\n", avgSpeed)
		}

		if len(failedURLs) > 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "\nFailed URLs:\n")
			for _, u := range failedURLs {
				fmt.Fprintf(cmd.OutOrStdout(), "  \033[31m✗\033[0m %s\n", u)
			}
			return fmt.Errorf("%d download(s) failed", failed)
		}

		return nil
	},
}

type downloadBatchRunner interface {
	DownloadBatch(context.Context, app.DownloadRequest) (app.DownloadBatchResult, error)
}

// downloadOneWithOverwrite keeps terminal prompting in the CLI while routing
// both the initial attempt and an approved overwrite retry through the service.
func downloadOneWithOverwrite(
	ctx context.Context,
	service downloadBatchRunner,
	rawURL string,
	options downloader.Options,
	reader *bufio.Reader,
	output io.Writer,
) (downloader.Result, bool, error) {
	batch, err := service.DownloadBatch(ctx, app.DownloadRequest{
		URLs: []string{rawURL}, Options: options, Concurrency: 1,
	})
	var result downloader.Result
	if len(batch.Items) > 0 {
		result = batch.Items[0].Result
	}
	if !errors.Is(err, downloader.ErrDirectoryExists) || options.Overwrite {
		return result, false, err
	}

	_, writeErr := fmt.Fprint(
		output,
		"\033[1;33m⚠  Directory already exists.\033[0m Overwrite? [y/N]: ",
	)
	if writeErr != nil {
		return downloader.Result{}, false, writeErr
	}
	response, readErr := reader.ReadString('\n')
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return downloader.Result{}, false, readErr
	}
	response = strings.ToLower(strings.TrimSpace(response))
	if response != "y" && response != "yes" {
		return downloader.Result{}, true, nil
	}

	options.Overwrite = true
	jobIDs := []string(nil)
	if len(batch.Items) > 0 && batch.Items[0].JobID != "" {
		jobIDs = []string{batch.Items[0].JobID}
	}
	batch, err = service.DownloadBatch(ctx, app.DownloadRequest{
		URLs: []string{rawURL}, JobIDs: jobIDs, Options: options, Concurrency: 1,
	})
	if len(batch.Items) > 0 {
		result = batch.Items[0].Result
	}
	return result, false, err
}

// safeURLForLog removes userinfo, query values and fragments before a URL
// is written to logs or terminal summaries. Invalid URLs are fully redacted.
func safeURLForLog(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "[redacted URL]"
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.ForceQuery = false
	parsed.Fragment = ""
	parsed.RawFragment = ""
	return parsed.String()
}

// readURLsFromFile reads URLs from a text file, one per line.
func readURLsFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}

// deduplicateURLs removes duplicate URLs while preserving order.
func deduplicateURLs(urls []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(urls))
	for _, url := range urls {
		if !seen[url] {
			seen[url] = true
			result = append(result, url)
		}
	}
	return result
}
