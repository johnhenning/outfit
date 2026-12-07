package cli

import (
	"fmt"
	"io"

	"github.com/johnhenning/outfit/internal/execute"
)

func printApplySummary(w io.Writer, planned int, results []execute.Result, journalDir string) {
	byStatus := make(map[string][]execute.Result)
	for _, result := range results {
		byStatus[result.Status] = append(byStatus[result.Status], result)
	}
	fmt.Fprintln(w, "\nSetup summary")
	fmt.Fprintf(w, "  %d installed, %d already present, %d failed, %d blocked, %d manual\n",
		len(byStatus["installed"]), len(byStatus["already-present"]), len(byStatus["failed"]),
		len(byStatus["skipped"]), len(byStatus["manual"]))
	if remaining := planned - len(results); remaining > 0 {
		fmt.Fprintf(w, "  Planned actions without a result: %d\n", remaining)
	}
	if journalDir != "" {
		fmt.Fprintf(w, "  Run journals: %s\n", journalDir)
	}

	followUps := []struct {
		status string
		label  string
	}{
		{"failed", "Failed installs"},
		{"skipped", "Blocked by prerequisites"},
		{"manual", "Manual steps"},
	}
	for _, group := range followUps {
		if len(byStatus[group.status]) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", group.label)
		for _, result := range byStatus[group.status] {
			fmt.Fprintf(w, "  - %s: %s\n", result.ActionID, result.Message)
		}
	}
	if len(byStatus["failed"]) > 0 || len(byStatus["skipped"]) > 0 || len(results) < planned {
		fmt.Fprintln(w, "\nRun outfit doctor to check prerequisites. After fixing the issue, rerun the same command.")
	}
}
