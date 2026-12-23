package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/spf13/cobra"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/jobs"
)

var jobsCmd = &cobra.Command{
	Use:   "jobs",
	Short: "Inspect persistent download job history",
}

var jobsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List persisted download jobs",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		store, err := openJobsStore()
		if err != nil {
			return errors.New("could not open job history")
		}
		service, err := app.NewJobHistoryService(store)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()
		items, err := service.List(ctx)
		if err != nil {
			return errors.New("could not read job history")
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(items); err != nil {
			return errors.New("could not write job history")
		}
		return nil
	},
}

var jobsShowCmd = &cobra.Command{
	Use:   "show <job-id>",
	Short: "Show one persisted download job",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openJobsStore()
		if err != nil {
			return errors.New("could not open job history")
		}
		service, err := app.NewJobHistoryService(store)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()
		job, err := service.Get(ctx, args[0])
		if err != nil {
			return errors.New("could not find a valid job with that ID")
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(job); err != nil {
			return errors.New("could not write job record")
		}
		return nil
	},
}

func openJobsStore() (*jobs.Store, error) {
	dir := jobsDirFlag
	if dir == "" {
		var err error
		dir, err = jobs.DefaultStoreDir()
		if err != nil {
			return nil, err
		}
	}
	return jobs.NewStore(dir)
}

func init() {
	rootCmd.AddCommand(jobsCmd)
	jobsCmd.AddCommand(jobsListCmd, jobsShowCmd)
}
