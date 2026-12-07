package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnhenning/outfit/internal/execute"
	"github.com/johnhenning/outfit/internal/platform"
)

func TestPrintApplySummary(t *testing.T) {
	tests := []struct {
		name       string
		planned    int
		results    []execute.Result
		journalDir string
		want       []string
		absent     []string
	}{
		{
			name:    "complete",
			planned: 2,
			results: []execute.Result{
				{ActionID: "pkg:jq", Status: "installed"},
				{ActionID: "pkg:git", Status: "already-present"},
			},
			journalDir: "state/runs",
			want:       []string{"1 installed, 1 already present, 0 failed, 0 blocked, 0 manual", "Run journals: state/runs"},
			absent:     []string{"Failed installs", "Manual steps", "outfit doctor"},
		},
		{
			name:    "partial run",
			planned: 5,
			results: []execute.Result{
				{ActionID: "pkg:jq", Status: "installed"},
				{ActionID: "pkg:uv", Status: "failed", Message: "Check the installer"},
				{ActionID: "pkg:ruff", Status: "skipped", Message: "prerequisite did not complete"},
				{ActionID: "pkg:app", Status: "manual", Message: "Sign in to finish"},
			},
			journalDir: "state/runs",
			want: []string{
				"1 installed, 0 already present, 1 failed, 1 blocked, 1 manual",
				"Planned actions without a result: 1",
				"Failed installs\n  - pkg:uv: Check the installer",
				"Blocked by prerequisites\n  - pkg:ruff: prerequisite did not complete",
				"Manual steps\n  - pkg:app: Sign in to finish",
				"outfit doctor", "rerun the same command",
			},
		},
		{
			name:    "manual only",
			planned: 1,
			results: []execute.Result{
				{ActionID: "pkg:app", Status: "manual", Message: "Sign in to finish"},
			},
			want:   []string{"0 failed, 0 blocked, 1 manual", "Manual steps\n  - pkg:app: Sign in to finish"},
			absent: []string{"Run journals:", "outfit doctor"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			printApplySummary(&output, tt.planned, tt.results, tt.journalDir)
			for _, want := range tt.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("missing %q in output:\n%s", want, output.String())
				}
			}
			for _, absent := range tt.absent {
				if strings.Contains(output.String(), absent) {
					t.Errorf("unexpected %q in output:\n%s", absent, output.String())
				}
			}
		})
	}
}

func TestSetupWithManualStep(t *testing.T) {
	target, err := platform.Current()
	if err != nil {
		t.Skipf("setup does not support this test host: %v", err)
	}
	if target.Family == "brew" {
		t.Skip("macOS plans always include a Homebrew prerequisite")
	}
	source := t.TempDir()
	manifest := strings.ReplaceAll(`schema: 1
name: manual fixture
packages:
 - id: app
   name: Example app
   category: apps
   installs:
     PLATFORM: {provider: manual, manual: Sign in to finish}
roles:
 test: {packages: [app]}
profiles:
 test: {role: test}
`, "PLATFORM", target.Key())
	if err := os.WriteFile(filepath.Join(source, "outfit.yaml"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"text", "json"} {
		t.Run(mode, func(t *testing.T) {
			var out, stderr bytes.Buffer
			state := t.TempDir()
			cmd := New("test")
			cmd.SetOut(&out)
			cmd.SetErr(&stderr)
			args := []string{"setup", "--source", source, "--profile", "test", "--state-dir", state, "--yes"}
			if mode == "json" {
				args = append(args, "--json")
			}
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if mode == "json" {
				var results []execute.Result
				if err := json.Unmarshal(out.Bytes(), &results); err != nil {
					t.Fatalf("setup stdout is not a JSON result array: %v\n%s", err, out.String())
				}
				if len(results) != 1 || results[0].Status != "manual" {
					t.Fatalf("unexpected results: %+v", results)
				}
				return
			}
			for _, want := range []string{"Setup summary", "Manual steps\n  - pkg:app: Sign in to finish", filepath.Join(state, "runs")} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q in output:\n%s", want, out.String())
				}
			}
		})
	}
}
