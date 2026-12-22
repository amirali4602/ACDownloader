package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/amirali4602/ACDownloader/internal/app"
)

func TestInspectCommandEmitsVersionedJSON(t *testing.T) {
	output := new(bytes.Buffer)
	root := t.TempDir()
	inspectCmd.SetOut(output)
	inspectCmd.SetContext(context.Background())
	t.Cleanup(func() {
		inspectCmd.SetOut(nil)
		inspectCmd.SetContext(nil)
	})

	if err := inspectCmd.RunE(inspectCmd, []string{root}); err != nil {
		t.Fatalf("inspect command error = %v", err)
	}
	var report app.InspectionReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatalf("inspect command did not emit JSON: %v", err)
	}
	if report.SchemaVersion != app.InspectionReportSchemaVersion || report.Plan == nil {
		t.Fatalf("unexpected inspection report: %#v", report)
	}
}
